import Foundation
import Vapor

enum MediaType: String, Codable, Sendable {
    case livePhoto = "live_photo"
    case image
    case video
}

struct MediaItem: Codable, Sendable {
    let type: MediaType
    let imageURL: String?
    let videoURL: String?

    enum CodingKeys: String, CodingKey {
        case type
        case imageURL = "image_url"
        case videoURL = "video_url"
    }

    func validated() throws -> ValidatedMediaItem {
        let image = try Self.validatedURL(imageURL, field: "image_url")
        let video = try Self.validatedURL(videoURL, field: "video_url")

        switch type {
        case .livePhoto:
            guard image != nil, video != nil else {
                throw LiveHubError.invalidTask("live_photo 必须同时提供 image_url 与 video_url")
            }
        case .image:
            guard image != nil else {
                throw LiveHubError.invalidTask("image 类型必须提供 image_url")
            }
        case .video:
            guard video != nil else {
                throw LiveHubError.invalidTask("video 类型必须提供 video_url")
            }
        }

        return ValidatedMediaItem(type: type, imageURL: image, videoURL: video)
    }

    private static func validatedURL(_ raw: String?, field: String) throws -> URL? {
        guard let raw else {
            return nil
        }
        let trimmed = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmed.isEmpty else {
            return nil
        }
        guard let url = URL(string: trimmed),
              let scheme = url.scheme?.lowercased(),
              scheme == "http" || scheme == "https",
              url.host != nil else {
            throw LiveHubError.invalidTask("\(field) 不是有效的 http(s) 地址")
        }
        return url
    }
}

struct ValidatedMediaItem: Sendable {
    let type: MediaType
    let imageURL: URL?
    let videoURL: URL?
}

/// Payload posted by livehub-router to POST /api/v1/tasks.
struct TaskRequest: Content, Sendable {
    let taskID: String
    let platform: String
    let title: String?
    let author: String?
    let albumName: String
    let saveToPhotos: Bool
    let headers: [String: String]?
    let items: [MediaItem]

    enum CodingKeys: String, CodingKey {
        case taskID = "task_id"
        case platform
        case title
        case author
        case albumName = "album_name"
        case saveToPhotos = "save_to_photos"
        case headers
        case items
    }

    init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        taskID = try container.decode(String.self, forKey: .taskID)
        platform = try container.decodeIfPresent(String.self, forKey: .platform) ?? "unknown"
        title = try container.decodeIfPresent(String.self, forKey: .title)
        author = try container.decodeIfPresent(String.self, forKey: .author)
        albumName = try container.decodeIfPresent(String.self, forKey: .albumName) ?? "LiveHub"
        saveToPhotos = try container.decodeIfPresent(Bool.self, forKey: .saveToPhotos) ?? true
        headers = try container.decodeIfPresent([String: String].self, forKey: .headers)
        items = try container.decode([MediaItem].self, forKey: .items)
    }

    func validated() throws -> ValidatedTask {
        let identifier = taskID.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !identifier.isEmpty else {
            throw LiveHubError.invalidTask("task_id 不能为空")
        }
        guard !items.isEmpty else {
            throw LiveHubError.invalidTask("items 不能为空")
        }

        var cleanHeaders: [String: String] = [:]
        for (name, value) in headers ?? [:] {
            guard !name.isEmpty,
                  !name.contains("\r"), !name.contains("\n"), !name.contains(":"),
                  !value.contains("\r"), !value.contains("\n") else {
                throw LiveHubError.invalidTask("headers 中包含非法的 HTTP 头")
            }
            cleanHeaders[name] = value
        }

        let album = albumName.trimmingCharacters(in: .whitespacesAndNewlines)
        return ValidatedTask(
            taskID: identifier,
            platform: platform,
            title: (title ?? "").trimmingCharacters(in: .whitespacesAndNewlines),
            author: (author ?? "").trimmingCharacters(in: .whitespacesAndNewlines),
            albumName: album.isEmpty ? "LiveHub" : album,
            saveToPhotos: saveToPhotos,
            headers: cleanHeaders,
            items: try items.map { try $0.validated() }
        )
    }
}

struct ValidatedTask: Sendable {
    let taskID: String
    let platform: String
    let title: String
    let author: String
    let albumName: String
    let saveToPhotos: Bool
    let headers: [String: String]
    let items: [ValidatedMediaItem]
}

struct TaskAcceptedResponse: Content, Sendable {
    let code: Int
    let message: String
    let taskID: String
    let status: String

    enum CodingKeys: String, CodingKey {
        case code
        case message
        case taskID = "task_id"
        case status
    }
}

struct TaskStatusResponse: Content, Sendable {
    let code: Int
    let message: String
    let taskID: String
    let status: String

    enum CodingKeys: String, CodingKey {
        case code
        case message
        case taskID = "task_id"
        case status
    }
}

struct HealthResponse: Content, Sendable {
    let status: String
}
