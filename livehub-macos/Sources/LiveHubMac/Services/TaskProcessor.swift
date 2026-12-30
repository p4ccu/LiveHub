import Foundation
import Vapor

/// Abstraction allowing tests to inject a deterministic processor into TaskQueue.
protocol TaskProcessing: Sendable {
    func process(_ task: ValidatedTask) async throws
}

/// Downloads every media item of a task and either writes it to Photos or to
/// the configured local directory. A struct because it has no mutable shared
/// state; blocking file/image work no longer serializes unrelated tasks.
struct TaskProcessor: Sendable, TaskProcessing {
    private let config: AppConfig
    private let downloader: Downloader
    private let liveMaker: LiveMaker
    private let photoSaver: PhotoSaver
    private let logger: Logger

    init(
        config: AppConfig,
        downloader: Downloader,
        liveMaker: LiveMaker,
        photoSaver: PhotoSaver,
        logger: Logger
    ) {
        self.config = config
        self.downloader = downloader
        self.liveMaker = liveMaker
        self.photoSaver = photoSaver
        self.logger = logger
    }

    func process(_ task: ValidatedTask) async throws {
        let workspace = FileManager.default.temporaryDirectory
            .appendingPathComponent(
                "LiveHub-\(FileNaming.sanitized(task.taskID))-\(UUID().uuidString)",
                isDirectory: true
            )
        do {
            try FileManager.default.createDirectory(at: workspace, withIntermediateDirectories: true)
        } catch {
            throw LiveHubError.taskFailed("无法创建临时目录: \(error.localizedDescription)")
        }
        defer {
            try? FileManager.default.removeItem(at: workspace)
        }

        let saveDirectory = config.saveDirectory
            .appendingPathComponent(FileNaming.sanitized(task.albumName), isDirectory: true)

        var failures: [String] = []
        for (index, item) in task.items.enumerated() {
            do {
                try await process(item, index: index, task: task, workspace: workspace, saveDirectory: saveDirectory)
            } catch {
                logger.error("media item failed", metadata: [
                    "task_id": .string(task.taskID),
                    "index": .stringConvertible(index + 1),
                    "error": .string(error.localizedDescription)
                ])
                AppLog.error("媒体处理失败：\(task.taskID) #\(index + 1) \(error.localizedDescription)")
                failures.append("#\(index + 1) \(error.localizedDescription)")
            }
        }

        guard failures.isEmpty else {
            throw LiveHubError.taskFailed(
                "\(failures.count)/\(task.items.count) 个媒体处理失败: " + failures.joined(separator: " | ")
            )
        }

        logger.info("task completed", metadata: [
            "task_id": .string(task.taskID),
            "platform": .string(task.platform),
            "author": .string(task.author),
            "items": .stringConvertible(task.items.count),
            "save_to_photos": .stringConvertible(task.saveToPhotos)
        ])
        AppLog.info("媒体已保存：\(task.taskID) items=\(task.items.count) author=\(task.author)")
    }

    private func process(
        _ item: ValidatedMediaItem,
        index: Int,
        task: ValidatedTask,
        workspace: URL,
        saveDirectory: URL
    ) async throws {
        let baseName = "\(FileNaming.sanitized(task.title.isEmpty ? task.taskID : task.title))-\(index + 1)"

        switch item.type {
        case .image:
            guard let imageURL = item.imageURL else {
                throw LiveHubError.invalidTask("image 缺少 image_url")
            }
            let file = try await downloader.download(
                from: imageURL,
                headers: task.headers,
                to: workspace,
                baseName: "\(baseName)-image",
                defaultExtension: "jpg"
            )
            if task.saveToPhotos {
                let photoFile = try liveMaker.imageForPhotoLibrary(
                    file,
                    outputDirectory: workspace,
                    baseName: "\(baseName)-photo",
                    author: task.author
                )
                try await photoSaver.saveImage(
                    at: photoFile,
                    albumName: task.albumName,
                    author: task.author
                )
            } else {
                let annotatedFile = try liveMaker.imageWithMetadata(
                    file,
                    outputDirectory: workspace,
                    baseName: "\(baseName)-author",
                    author: task.author
                )
                try FileNaming.move(annotatedFile, into: saveDirectory, preferredBaseName: baseName)
            }

        case .video:
            guard let videoURL = item.videoURL else {
                throw LiveHubError.invalidTask("video 缺少 video_url")
            }
            let file = try await downloader.download(
                from: videoURL,
                headers: task.headers,
                to: workspace,
                baseName: "\(baseName)-video",
                defaultExtension: "mp4"
            )
            let annotatedFile = try await liveMaker.videoWithAuthorMetadata(
                file,
                outputDirectory: workspace,
                baseName: "\(baseName)-author",
                author: task.author
            )
            if task.saveToPhotos {
                try await photoSaver.saveVideo(
                    at: annotatedFile,
                    albumName: task.albumName,
                    author: task.author
                )
            } else {
                try FileNaming.move(annotatedFile, into: saveDirectory, preferredBaseName: baseName)
            }

        case .livePhoto:
            guard let imageURL = item.imageURL, let videoURL = item.videoURL else {
                throw LiveHubError.invalidTask("live_photo 缺少 image_url 或 video_url")
            }

            async let stillImage = downloader.download(
                from: imageURL,
                headers: task.headers,
                to: workspace,
                baseName: "\(baseName)-still-source",
                defaultExtension: "jpg"
            )
            async let motionVideo = downloader.download(
                from: videoURL,
                headers: task.headers,
                to: workspace,
                baseName: "\(baseName)-motion-source",
                defaultExtension: "mp4"
            )
            let (imageFile, videoFile) = try await (stillImage, motionVideo)

            let pair = try await liveMaker.makeLivePhoto(
                imageURL: imageFile,
                videoURL: videoFile,
                outputDirectory: workspace,
                baseName: baseName,
                author: task.author
            )

            if task.saveToPhotos {
                try await photoSaver.saveLivePhoto(
                    imageURL: pair.image,
                    videoURL: pair.video,
                    albumName: task.albumName,
                    author: task.author
                )
            } else {
                try FileNaming.movePair(
                    image: pair.image,
                    video: pair.video,
                    into: saveDirectory,
                    baseName: "\(baseName) (实况)"
                )
            }
        }
    }
}
