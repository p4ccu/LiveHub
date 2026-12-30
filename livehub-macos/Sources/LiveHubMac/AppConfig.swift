import Foundation

/// Runtime configuration read from the environment, matching the variables
/// documented in the README.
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

    static func load(environment: [String: String]) throws -> AppConfig {
        func value(_ key: String) -> String? {
            guard let raw = environment[key] else {
                return nil
            }
            let trimmed = raw.trimmingCharacters(in: .whitespacesAndNewlines)
            return trimmed.isEmpty ? nil : trimmed
        }

        guard let token = value("LIVEHUB_AUTH_TOKEN") else {
            throw LiveHubError.configuration("必须设置 LIVEHUB_AUTH_TOKEN")
        }

        let port = Int(value("LIVEHUB_PORT") ?? "9090") ?? -1
        guard (1...65535).contains(port) else {
            throw LiveHubError.configuration("LIVEHUB_PORT 必须是 1-65535 的整数")
        }

        let concurrency = Int(value("LIVEHUB_MAX_CONCURRENCY") ?? "2") ?? -1
        guard concurrency > 0 else {
            throw LiveHubError.configuration("LIVEHUB_MAX_CONCURRENCY 必须是正整数")
        }

        let timeout = Double(value("LIVEHUB_DOWNLOAD_TIMEOUT") ?? "120") ?? -1
        guard timeout > 0 else {
            throw LiveHubError.configuration("LIVEHUB_DOWNLOAD_TIMEOUT 必须是正数（秒）")
        }

        let maxDownloadMB = Int(value("LIVEHUB_MAX_DOWNLOAD_MB") ?? "512") ?? -1
        guard maxDownloadMB > 0 else {
            throw LiveHubError.configuration("LIVEHUB_MAX_DOWNLOAD_MB 必须是正整数")
        }

        let saveDirectory: URL
        if let path = value("LIVEHUB_SAVE_DIR") {
            saveDirectory = URL(
                fileURLWithPath: (path as NSString).expandingTildeInPath,
                isDirectory: true
            )
        } else {
            saveDirectory = FileManager.default.homeDirectoryForCurrentUser
                .appendingPathComponent("Library/Application Support/LiveHub/downloads", isDirectory: true)
        }

        do {
            try FileManager.default.createDirectory(at: saveDirectory, withIntermediateDirectories: true)
        } catch {
            throw LiveHubError.configuration("无法创建保存目录 \(saveDirectory.path): \(error.localizedDescription)")
        }

        return AppConfig(
            hostname: value("LIVEHUB_HOST") ?? "0.0.0.0",
            port: port,
            authToken: token,
            saveDirectory: saveDirectory,
            maxConcurrentTasks: concurrency,
            downloadTimeout: timeout,
            maxDownloadBytes: Int64(maxDownloadMB) * 1024 * 1024
        )
    }
}
