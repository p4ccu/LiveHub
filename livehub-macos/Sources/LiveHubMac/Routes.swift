import Vapor

func configure(_ app: Application, config: AppConfig) throws {
    app.http.server.configuration.hostname = config.hostname
    app.http.server.configuration.port = config.port
    app.routes.defaultMaxBodySize = "1mb"

    let processor = TaskProcessor(
        config: config,
        downloader: Downloader(timeout: config.downloadTimeout),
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
