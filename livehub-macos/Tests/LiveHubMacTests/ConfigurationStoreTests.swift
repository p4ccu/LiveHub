import Foundation
import Testing
@testable import LiveHubMac

@Suite("ConfigurationStore")
struct ConfigurationStoreTests {
    @Test func configFileOverridesEnvironmentAndUsesPrivatePermissions() throws {
        let root = FileManager.default.temporaryDirectory
            .appendingPathComponent("LiveHubConfigTests-\(UUID().uuidString)", isDirectory: true)
        try FileManager.default.createDirectory(at: root, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: root) }

        let fileURL = root.appendingPathComponent("config.json")
        let saved = StoredConfig(
            hostname: "127.0.0.1",
            port: 19090,
            authToken: "file-token",
            saveDirectory: root.appendingPathComponent("downloads").path,
            maxConcurrentTasks: 4,
            downloadTimeout: 45,
            maxDownloadMB: 256
        )
        try ConfigurationStore.save(saved, to: fileURL)

        let attributes = try FileManager.default.attributesOfItem(atPath: fileURL.path)
        let permissions = (attributes[.posixPermissions] as? NSNumber)?.intValue ?? 0
        #expect(permissions & 0o777 == 0o600)

        let config = try AppConfig.load(
            environment: [
                "LIVEHUB_HOST": "0.0.0.0",
                "LIVEHUB_PORT": "9090",
                "LIVEHUB_AUTH_TOKEN": "env-token",
                "LIVEHUB_SAVE_DIR": root.appendingPathComponent("env-downloads").path,
                "LIVEHUB_MAX_CONCURRENCY": "2",
                "LIVEHUB_DOWNLOAD_TIMEOUT": "120",
                "LIVEHUB_MAX_DOWNLOAD_MB": "512"
            ],
            configFile: fileURL
        )
        #expect(config.hostname == "127.0.0.1")
        #expect(config.port == 19090)
        #expect(config.authToken == "file-token")
        #expect(config.maxConcurrentTasks == 4)
        #expect(config.downloadTimeout == 45)
        #expect(config.maxDownloadBytes == 256 * 1024 * 1024)
        #expect(config.saveDirectory.path.hasSuffix("downloads"))
    }

    @Test func validationRejectsInvalidFields() {
        var invalidPort = StoredConfig.fromEnvironment([:])
        invalidPort.authToken = "token"
        invalidPort.port = 0
        expectValidationFailure(invalidPort)

        var missingToken = StoredConfig.fromEnvironment([:])
        missingToken.authToken = ""
        expectValidationFailure(missingToken)

        var invalidConcurrency = StoredConfig.fromEnvironment([:])
        invalidConcurrency.authToken = "token"
        invalidConcurrency.maxConcurrentTasks = 0
        expectValidationFailure(invalidConcurrency)
    }

    private func expectValidationFailure(_ config: StoredConfig) {
        var threw = false
        do {
            _ = try config.validated()
        } catch {
            threw = true
        }
        #expect(threw)
    }
}
