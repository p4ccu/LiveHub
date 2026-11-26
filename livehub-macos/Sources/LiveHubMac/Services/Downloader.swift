import Foundation

/// URLSession-based downloader that forwards the per-task headers supplied by
/// the router (needed by CDNs with Referer / User-Agent checks).
struct Downloader: Sendable {
    let timeout: TimeInterval

    private static let defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) " +
        "AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"
    private static let acceptHeader = "image/jpeg,image/png,image/heic,image/heif," +
        "video/mp4,video/quicktime,*/*;q=0.5"
    private static let acceptedExtensions: Set<String> = [
        "jpg", "jpeg", "png", "heic", "heif", "webp", "gif", "mp4", "mov", "m4v"
    ]

    func download(
        from url: URL,
        headers: [String: String],
        to directory: URL,
        baseName: String,
        defaultExtension: String
    ) async throws -> URL {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.timeoutIntervalForRequest = timeout
        configuration.timeoutIntervalForResource = max(timeout, 600)
        configuration.httpMaximumConnectionsPerHost = 4
        configuration.requestCachePolicy = .reloadIgnoringLocalCacheData

        let session = URLSession(configuration: configuration)
        defer { session.finishTasksAndInvalidate() }

        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        request.setValue(Self.defaultUserAgent, forHTTPHeaderField: "User-Agent")
        request.setValue(Self.acceptHeader, forHTTPHeaderField: "Accept")
        for (name, value) in headers {
            request.setValue(value, forHTTPHeaderField: name)
        }

        let downloadResult: (URL, URLResponse)
        do {
            downloadResult = try await session.download(for: request)
        } catch {
            throw LiveHubError.downloadFailed("\(url.absoluteString): \(error.localizedDescription)")
        }
        let temporaryURL = downloadResult.0
        let response = downloadResult.1

        guard let httpResponse = response as? HTTPURLResponse else {
            throw LiveHubError.downloadFailed("\(url.absoluteString): 非 HTTP 响应")
        }
        guard (200..<300).contains(httpResponse.statusCode) else {
            let snippet = (try? String(contentsOf: temporaryURL, encoding: .utf8))
                .map { String($0.prefix(300)) } ?? ""
            throw LiveHubError.httpStatus(httpResponse.statusCode, snippet)
        }

        let attributes = try? FileManager.default.attributesOfItem(atPath: temporaryURL.path)
        let size = (attributes?[.size] as? NSNumber)?.intValue ?? 0
        guard size > 0 else {
            throw LiveHubError.emptyFile(url.lastPathComponent)
        }

        let fileExtension = Self.fileExtension(for: url, response: httpResponse, fallback: defaultExtension)
        do {
            try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
            let destination = FileNaming.uniqueDestination(
                in: directory,
                baseName: baseName,
                fileExtension: fileExtension
            )
            try FileManager.default.moveItem(at: temporaryURL, to: destination)
            return destination
        } catch {
            throw LiveHubError.downloadFailed("无法保存文件: \(error.localizedDescription)")
        }
    }

    private static func fileExtension(
        for url: URL,
        response: HTTPURLResponse,
        fallback: String
    ) -> String {
        let pathExtension = url.pathExtension.lowercased()
        if acceptedExtensions.contains(pathExtension) {
            return pathExtension == "jpeg" ? "jpg" : pathExtension
        }

        switch response.mimeType?.lowercased() {
        case "image/jpeg":
            return "jpg"
        case "image/png":
            return "png"
        case "image/heic", "image/heif":
            return "heic"
        case "image/webp":
            return "webp"
        case "image/gif":
            return "gif"
        case "video/mp4":
            return "mp4"
        case "video/quicktime":
            return "mov"
        default:
            return fallback
        }
    }
}
