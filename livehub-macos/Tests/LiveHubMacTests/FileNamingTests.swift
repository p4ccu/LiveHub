import Foundation
import Testing
@testable import LiveHubMac

@Suite("FileNaming")
struct FileNamingTests {
    @Test func sanitizesFinderUnsafeCharacters() {
        #expect(FileNaming.sanitized("a/b\\c:*?\"<>|\n") == "a_b_c")
        #expect(FileNaming.sanitized("") == "LiveHub")
        #expect(FileNaming.sanitized(" ... ") == "LiveHub")
        #expect(FileNaming.sanitized(String(repeating: "a", count: 80)).count == 60)
    }

    @Test func pairedDestinationsShareOneConflictFreeBaseName() throws {
        let directory = FileManager.default.temporaryDirectory
            .appendingPathComponent("LiveHubTests-\(UUID().uuidString)", isDirectory: true)
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: directory) }

        try Data("existing".utf8).write(
            to: directory.appendingPathComponent("旅行_实况.jpg")
        )
        try Data("existing-video".utf8).write(
            to: directory.appendingPathComponent("旅行_实况-2.mov")
        )

        let destinations = FileNaming.pairedDestinations(
            in: directory,
            baseName: "旅行/实况",
            imageExtension: "jpg",
            videoExtension: "mov"
        )
        #expect(destinations.image.lastPathComponent == "旅行_实况-3.jpg")
        #expect(destinations.video.lastPathComponent == "旅行_实况-3.mov")
        #expect(
            destinations.image.deletingPathExtension().lastPathComponent
                == destinations.video.deletingPathExtension().lastPathComponent
        )
    }

    @Test func movePairMovesBothFiles() throws {
        let root = FileManager.default.temporaryDirectory
            .appendingPathComponent("LiveHubTests-\(UUID().uuidString)", isDirectory: true)
        let source = root.appendingPathComponent("source", isDirectory: true)
        let destination = root.appendingPathComponent("destination", isDirectory: true)
        try FileManager.default.createDirectory(at: source, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: root) }

        let image = source.appendingPathComponent("still.jpg")
        let video = source.appendingPathComponent("motion.mov")
        try Data("image".utf8).write(to: image)
        try Data("video".utf8).write(to: video)

        let moved = try FileNaming.movePair(
            image: image,
            video: video,
            into: destination,
            baseName: "Live/Photo"
        )
        #expect(moved.image.lastPathComponent == "Live_Photo.jpg")
        #expect(moved.video.lastPathComponent == "Live_Photo.mov")
        #expect(FileManager.default.fileExists(atPath: moved.image.path))
        #expect(FileManager.default.fileExists(atPath: moved.video.path))
    }
}
