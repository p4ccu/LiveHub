import Foundation
import Vapor

func configure(
    _ app: Application,
    config: AppConfig,
    onRestart: @escaping @Sendable () -> Void = {}
) throws {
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

    try routes(app, config: config, queue: queue, registry: registry, onRestart: onRestart)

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
    registry: TaskRegistry,
    onRestart: @escaping @Sendable () -> Void = {}
) throws {
    app.get("healthz") { _ -> HealthResponse in
        HealthResponse(status: "ok")
    }
    app.get { _ -> Response in
        WebAdminPage.response()
    }
    app.get("admin") { _ -> Response in
        WebAdminPage.response()
    }

    let secured = app.grouped("api", "v1")
        .grouped(BearerAuthMiddleware(token: config.authToken))
    let admin = secured.grouped("admin")

    admin.get("status") { _ async -> AdminStatusResponse in
        let taskCount = await registry.count()
        let version = Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String ?? "dev"
        return AdminStatusResponse(
            status: "ok",
            hostname: config.hostname,
            port: config.port,
            saveDirectory: config.saveDirectory.path,
            maxConcurrentTasks: config.maxConcurrentTasks,
            downloadTimeout: config.downloadTimeout,
            maxDownloadMB: Int(config.maxDownloadBytes / (1024 * 1024)),
            taskCount: taskCount,
            version: version
        )
    }

    admin.get("logs") { request async -> AdminLogsResponse in
        let requested = (try? request.query.get(Int.self, at: "limit")) ?? 200
        let limit = max(1, min(requested, 500))
        let entries = AppLogStore.shared.snapshot(limit: limit).map { entry in
            AdminLogEntry(
                id: entry.id,
                timestamp: entry.timestamp,
                level: entry.level,
                message: entry.message
            )
        }
        return AdminLogsResponse(entries: entries)
    }

    admin.get("tasks") { _ async -> AdminTasksResponse in
        let snapshots = await registry.allSnapshots(limit: 100)
        let tasks = snapshots.map { snapshot in
            AdminTaskItem(
                taskID: snapshot.taskID,
                status: snapshot.state.rawValue,
                message: snapshot.message,
                updatedAt: snapshot.updatedAt.timeIntervalSince1970
            )
        }
        return AdminTasksResponse(tasks: tasks)
    }

    admin.get("config") { _ async throws -> AdminConfigResponse in
        let stored = try ConfigurationStore.loadMerged()
        return AdminConfigResponse(
            hostname: stored.hostname,
            port: stored.port,
            saveDirectory: stored.saveDirectory,
            maxConcurrentTasks: stored.maxConcurrentTasks,
            downloadTimeout: stored.downloadTimeout,
            maxDownloadMB: stored.maxDownloadMB,
            authTokenSet: !stored.authToken.isEmpty
        )
    }

    admin.put("config") { request async throws -> AdminConfigSaveResponse in
        let update = try request.content.decode(AdminConfigUpdate.self)
        let current = try ConfigurationStore.loadMerged()
        var next = current
        next.hostname = update.hostname
        next.port = update.port
        next.saveDirectory = update.saveDirectory
        next.maxConcurrentTasks = update.maxConcurrentTasks
        next.downloadTimeout = update.downloadTimeout
        next.maxDownloadMB = update.maxDownloadMB
        if let token = update.authToken?.trimmingCharacters(in: .whitespacesAndNewlines),
           !token.isEmpty {
            next.authToken = token
        }
        do {
            try ConfigurationStore.save(next)
        } catch {
            throw Abort(.badRequest, reason: error.localizedDescription)
        }
        AppLog.info("Web 管理已保存配置：\(next.hostname):\(next.port)，服务即将重启")
        onRestart()
        return AdminConfigSaveResponse(
            code: 0,
            message: "配置已保存，服务正在重启",
            port: next.port
        )
    }

    secured.post("tasks") { request async throws -> TaskAcceptedResponse in
        let decoded = try request.content.decode(TaskRequest.self)

        let task: ValidatedTask
        do {
            task = try decoded.validated()
        } catch {
            throw Abort(.badRequest, reason: error.localizedDescription)
        }

        await registry.markQueued(task.taskID)
        AppLog.info("收到任务：\(task.taskID) platform=\(task.platform) author=\(task.author)")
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
