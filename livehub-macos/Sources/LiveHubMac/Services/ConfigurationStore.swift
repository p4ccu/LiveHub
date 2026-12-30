import Foundation

/// User-editable configuration persisted by the macOS control panel. Values in
/// config.json override launchd environment variables so the UI can apply
/// changes without regenerating the LaunchAgent plist.
struct StoredConfig: Codable, Sendable, Equatable {
    var hostname: String
    var port: Int
    var authToken: String
    var saveDirectory: String
    var maxConcurrentTasks: Int
    var downloadTimeout: Double
    var maxDownloadMB: Int

    static let defaultHostname = "0.0.0.0"
    static let defaultPort = 9090
    static let defaultMaxConcurrentTasks = 2
    static let defaultDownloadTimeout = 120.0
    static let defaultMaxDownloadMB = 512
    static let defaultSaveDirectory = "~/Library/Application Support/LiveHub/downloads"

    static func fromEnvironment(_ environment: [String: String]) -> StoredConfig {
        func value(_ key: String) -> String? {
            guard let raw = environment[key] else {
                return nil
            }
            let trimmed = raw.trimmingCharacters(in: .whitespacesAndNewlines)
            return trimmed.isEmpty ? nil : trimmed
        }

        return StoredConfig(
            hostname: value("LIVEHUB_HOST") ?? defaultHostname,
            port: Int(value("LIVEHUB_PORT") ?? String(defaultPort)) ?? -1,
            authToken: value("LIVEHUB_AUTH_TOKEN") ?? "",
            saveDirectory: value("LIVEHUB_SAVE_DIR") ?? defaultSaveDirectory,
            maxConcurrentTasks: Int(value("LIVEHUB_MAX_CONCURRENCY") ?? String(defaultMaxConcurrentTasks)) ?? -1,
            downloadTimeout: Double(value("LIVEHUB_DOWNLOAD_TIMEOUT") ?? String(defaultDownloadTimeout)) ?? -1,
            maxDownloadMB: Int(value("LIVEHUB_MAX_DOWNLOAD_MB") ?? String(defaultMaxDownloadMB)) ?? -1
        )
    }

    func validated() throws -> StoredConfig {
        var clean = self
        clean.hostname = hostname.trimmingCharacters(in: .whitespacesAndNewlines)
        if clean.hostname.isEmpty {
            clean.hostname = Self.defaultHostname
        }
        guard (1...65535).contains(clean.port) else {
            throw LiveHubError.configuration("LIVEHUB_PORT 必须是 1-65535 的整数")
        }
        clean.authToken = authToken.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !clean.authToken.isEmpty else {
            throw LiveHubError.configuration("必须设置 LIVEHUB_AUTH_TOKEN")
        }
        clean.saveDirectory = saveDirectory.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !clean.saveDirectory.isEmpty else {
            throw LiveHubError.configuration("LIVEHUB_SAVE_DIR 不能为空")
        }
        guard clean.maxConcurrentTasks > 0 else {
            throw LiveHubError.configuration("LIVEHUB_MAX_CONCURRENCY 必须是正整数")
        }
        guard clean.downloadTimeout > 0 else {
            throw LiveHubError.configuration("LIVEHUB_DOWNLOAD_TIMEOUT 必须是正数（秒）")
        }
        guard clean.maxDownloadMB > 0 else {
            throw LiveHubError.configuration("LIVEHUB_MAX_DOWNLOAD_MB 必须是正整数")
        }
        return clean
    }
}

/// Read/write helper for the UI-managed config.json.
enum ConfigurationStore {
    static var directoryURL: URL {
        FileManager.default.homeDirectoryForCurrentUser
            .appendingPathComponent("Library/Application Support/LiveHub", isDirectory: true)
    }

    static var fileURL: URL {
        directoryURL.appendingPathComponent("config.json", isDirectory: false)
    }

    static func loadFile(from url: URL = ConfigurationStore.fileURL) throws -> StoredConfig? {
        guard FileManager.default.fileExists(atPath: url.path) else {
            return nil
        }
        let data = try Data(contentsOf: url)
        return try JSONDecoder().decode(StoredConfig.self, from: data)
    }

    static func save(_ config: StoredConfig, to url: URL = ConfigurationStore.fileURL) throws {
        let clean = try config.validated()
        let directory = url.deletingLastPathComponent()
        try FileManager.default.createDirectory(
            at: directory,
            withIntermediateDirectories: true,
            attributes: [.posixPermissions: 0o700]
        )
        let encoder = JSONEncoder()
        encoder.outputFormatting = [.prettyPrinted, .sortedKeys]
        let data = try encoder.encode(clean)
        try data.write(to: url, options: [.atomic])
        try FileManager.default.setAttributes(
            [.posixPermissions: 0o600],
            ofItemAtPath: url.path
        )
    }

    /// Loads environment values as defaults and overlays config.json when present.
    static func loadMerged(
        environment: [String: String] = ProcessInfo.processInfo.environment,
        fileURL: URL = ConfigurationStore.fileURL
    ) throws -> StoredConfig {
        var config = StoredConfig.fromEnvironment(environment)
        if let stored = try loadFile(from: fileURL) {
            config.hostname = stored.hostname
            config.port = stored.port
            config.authToken = stored.authToken
            config.saveDirectory = stored.saveDirectory
            config.maxConcurrentTasks = stored.maxConcurrentTasks
            config.downloadTimeout = stored.downloadTimeout
            config.maxDownloadMB = stored.maxDownloadMB
        }
        return config
    }
}
