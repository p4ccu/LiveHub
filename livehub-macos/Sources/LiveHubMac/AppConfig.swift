import Foundation

/// Runtime configuration: environment variables provide defaults, and the
/// UI-managed config.json (when present) overrides them.
struct AppConfig: Sendable {
    let hostname: String
    let port: Int
    let authToken: String
    let saveDirectory: URL
    let maxConcurrentTasks: Int
    let downloadTimeout: TimeInterval
    let maxDownloadBytes: Int64

    static func load() throws -> AppConfig {
        try load(environment: ProcessInfo.processInfo.environment)
    }

    static func load(
        environment: [String: String],
        configFile: URL = ConfigurationStore.fileURL
    ) throws -> AppConfig {
        let stored = try ConfigurationStore.loadMerged(
            environment: environment,
            fileURL: configFile
        )
        let clean = try stored.validated()

        let saveDirectory = URL(
            fileURLWithPath: (clean.saveDirectory as NSString).expandingTildeInPath,
            isDirectory: true
        )
        do {
            try FileManager.default.createDirectory(at: saveDirectory, withIntermediateDirectories: true)
        } catch {
            throw LiveHubError.configuration("无法创建保存目录 \(saveDirectory.path): \(error.localizedDescription)")
        }

        return AppConfig(
            hostname: clean.hostname,
            port: clean.port,
            authToken: clean.authToken,
            saveDirectory: saveDirectory,
            maxConcurrentTasks: clean.maxConcurrentTasks,
            downloadTimeout: clean.downloadTimeout,
            maxDownloadBytes: Int64(clean.maxDownloadMB) * 1024 * 1024
        )
    }
}
