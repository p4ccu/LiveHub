import Foundation
import Testing
@testable import LiveHubMac

@Suite("TaskRequest")
struct TaskRequestTests {
    @Test func decodesGoRouterContract() throws {
        let json = """
        {
          "task_id": "lh_20261230_abcdef",
          "platform": "xiaohongshu",
          "title": "作品标题",
          "author": "作者昵称",
          "album_name": "旅行",
          "save_to_photos": false,
          "headers": {"Referer": "https://www.xiaohongshu.com/", "User-Agent": "LiveHubTest"},
          "items": [
            {"type": "image", "image_url": "https://img.example/1.jpg"},
            {"type": "video", "video_url": "https://vid.example/1.mp4"},
            {"type": "live_photo", "image_url": "https://img.example/2.jpg", "video_url": "https://vid.example/2.mov"}
          ]
        }
        """

        let request = try JSONDecoder().decode(TaskRequest.self, from: Data(json.utf8))
        let task = try request.validated()

        #expect(task.taskID == "lh_20261230_abcdef")
        #expect(task.platform == "xiaohongshu")
        #expect(task.title == "作品标题")
        #expect(task.author == "作者昵称")
        #expect(task.albumName == "旅行")
        #expect(task.saveToPhotos == false)
        #expect(task.headers["Referer"] == "https://www.xiaohongshu.com/")
        #expect(task.items.count == 3)
        #expect(task.items[0].type == .image)
        #expect(task.items[1].type == .video)
        #expect(task.items[2].type == .livePhoto)
        #expect(task.items[2].videoURL?.absoluteString == "https://vid.example/2.mov")
    }

    @Test func optionalFieldsUseServerDefaults() throws {
        let json = """
        {
          "task_id": "task-default",
          "items": [{"type": "image", "image_url": "https://img.example/1.jpg"}]
        }
        """

        let request = try JSONDecoder().decode(TaskRequest.self, from: Data(json.utf8))
        let task = try request.validated()
        #expect(task.platform == "unknown")
        #expect(task.title == "")
        #expect(task.author == "")
        #expect(task.albumName == "LiveHub")
        #expect(task.saveToPhotos == true)
        #expect(task.headers.isEmpty)
    }

    @Test func validationRejectsInvalidPayloads() throws {
        let cases: [(String, String)] = [
            ("empty items", #"{"task_id":"t","items":[]}"#),
            ("empty task id", #"{"task_id":"  ","items":[{"type":"image","image_url":"https://img.example/1.jpg"}]}"#),
            ("image missing image_url", #"{"task_id":"t","items":[{"type":"image"}]}"#),
            ("video missing video_url", #"{"task_id":"t","items":[{"type":"video"}]}"#),
            ("live photo missing video", #"{"task_id":"t","items":[{"type":"live_photo","image_url":"https://img.example/1.jpg"}]}"#),
            ("non-http URL", #"{"task_id":"t","items":[{"type":"image","image_url":"ftp://img.example/1.jpg"}]}"#),
            ("newline header", #"{"task_id":"t","headers":{"X-Test":"bad\nvalue"},"items":[{"type":"image","image_url":"https://img.example/1.jpg"}]}"#)
        ]

        for (name, json) in cases {
            let request = try JSONDecoder().decode(TaskRequest.self, from: Data(json.utf8))
            var threw = false
            do {
                _ = try request.validated()
            } catch {
                threw = true
            }
            #expect(threw, "\(name) should throw")
        }
    }
}
