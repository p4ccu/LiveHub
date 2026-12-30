import Foundation
import Vapor

func configure(_ app: Application, config: AppConfig) throws {
    app.http.server.configuration.hostname = config.hostname
    app.http.server.configuration.port = config.port
    app.routes.defaultMaxBodySize = "1mb"

    let processor = TaskProcessor(
        config: config,
        downloader: Downloader(
            timeout: config.downloadTimeout,
            maxDownloadBytes: config.maxDownloadBytes
        ),
        liveMaker: LiveMaker(),
        photoSaver: PhotoSaver(),
        logger: app.logger
    )
    let registry = TaskRegistry()
    let queue = TaskQueue(
        processor: processor,
        registry: registry,
        maxConcurrency: config.maxConcurrentTasks
    )
    app.lifecycle.use(GracefulShutdownHandler(queue: queue))

    try routes(app, config: config, queue: queue, registry: registry)

    app.logger.info("LiveHubMac configured", metadata: [
        "host": .string(config.hostname),
        "port": .stringConvertible(config.port),
        "save_dir": .string(config.saveDirectory.path),
        "concurrency": .stringConvertible(config.maxConcurrentTasks)
    ])
}

func routes(
    _ app: Application,
    config: AppConfig,
    queue: TaskQueue,
    registry: TaskRegistry
) throws {
    app.get("healthz") { _ -> HealthResponse in
        HealthResponse(status: "ok")
    }

    let secured = app.grouped("api", "v1")
        .grouped(BearerAuthMiddleware(token: config.authToken))

    secured.post("tasks") { request async throws -> TaskAcceptedResponse in
        let decoded = try request.content.decode(TaskRequest.self)

        let task: ValidatedTask
        do {
            task = try decoded.validated()
        } catch {
            throw Abort(.badRequest, reason: error.localizedDescription)
        }

        await registry.markQueued(task.taskID)
        await queue.submit(task)
        return TaskAcceptedResponse(
            code: 0,
            message: "任务已接收",
            taskID: task.taskID,
            status: TaskSnapshot.State.queued.rawValue
        )
    }

    secured.get("tasks", ":taskID") { request async throws -> TaskStatusResponse in
        guard let taskID = request.parameters.get("taskID"), !taskID.isEmpty else {
            throw Abort(.badRequest, reason: "task_id is required")
        }
        guard let snapshot = await registry.snapshot(for: taskID) else {
            throw Abort(.notFound, reason: "task not found")
        }
        return TaskStatusResponse(
            code: 0,
            message: snapshot.message,
            taskID: taskID,
            status: snapshot.state.rawValue
        )
    }
}

/// Waits for in-flight downloads/PhotoKit writes during graceful shutdown.
struct GracefulShutdownHandler: LifecycleHandler {
    let queue: TaskQueue
    let timeout: TimeInterval

    init(queue: TaskQueue, timeout: TimeInterval = 30) {
        self.queue = queue
        self.timeout = timeout
    }

    func willBoot(_ application: Application) throws {}
    func didBoot(_ application: Application) throws {}

    func shutdown(_ application: Application) {
        let semaphore = DispatchSemaphore(value: 0)
        let queue = self.queue
        let timeout = self.timeout
        Task.detached {
            await queue.waitUntilIdle(timeout: timeout)
            semaphore.signal()
        }
        if semaphore.wait(timeout: .now() + timeout + 1) == .timedOut {
            application.logger.warning("graceful shutdown timed out waiting for tasks")
        }
    }

    func shutdownAsync(_ application: Application) async {
        await queue.waitUntilIdle(timeout: timeout)
    }
}
