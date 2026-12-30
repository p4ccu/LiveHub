import CoreGraphics
import Foundation
import ImageIO
import Testing
import UniformTypeIdentifiers
@testable import LiveHubMac

@Suite("MediaMetadataWriter")
struct MediaMetadataWriterTests {
    @Test func imagePropertiesSetArtistAndByline() {
        let properties = MediaMetadataWriter.imageProperties(author: " 作者昵称 ")
        let tiff = properties[kCGImagePropertyTIFFDictionary as String] as? [String: Any]
        let iptc = properties[kCGImagePropertyIPTCDictionary as String] as? [String: Any]

        #expect(tiff?[kCGImagePropertyTIFFArtist as String] as? String == "作者昵称")
        #expect(iptc?[kCGImagePropertyIPTCByline as String] as? String == "作者昵称")
        #expect(stringValue(iptc?[kCGImagePropertyIPTCKeywords as String]) == "作者昵称")
        #expect(iptc?[kCGImagePropertyIPTCCaptionAbstract as String] as? String == "作者：作者昵称")
        let comment = MediaMetadataWriter.videoCaptionMetadataItems(author: "作者昵称")
        #expect(comment.count == 1)
        #expect(comment.first?.key as? String == "com.apple.quicktime.comment")
        #expect(comment.first?.value as? String == "作者：作者昵称")
    }

    @Test func blankAuthorIsIgnored() {
        let properties = MediaMetadataWriter.imageProperties(author: "   ")
        #expect(properties[kCGImagePropertyTIFFDictionary as String] == nil)
        #expect(properties[kCGImagePropertyIPTCDictionary as String] == nil)
        #expect(MediaMetadataWriter.videoArtistMetadataItems(author: "  ").isEmpty)
    }

    @Test func writesAuthorIntoImageMetadata() throws {
        let directory = FileManager.default.temporaryDirectory
            .appendingPathComponent("LiveHubMetadataTests-\(UUID().uuidString)", isDirectory: true)
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: directory) }

        let sourceURL = directory.appendingPathComponent("source.jpg")
        try writeTestJPEG(to: sourceURL)

        let outputURL = directory.appendingPathComponent("output.jpg")
        try MediaMetadataWriter.writeImageCopy(
            from: sourceURL,
            to: outputURL,
            author: "作者昵称"
        )

        guard let written = CGImageSourceCreateWithURL(outputURL as CFURL, nil) else {
            Issue.record("无法读取输出图片")
            return
        }
        let rawProperties = CGImageSourceCopyPropertiesAtIndex(written, 0, nil)
        guard let properties = rawProperties as? [String: Any] else {
            Issue.record("无法读取输出图片属性")
            return
        }
        let tiff = properties[kCGImagePropertyTIFFDictionary as String] as? [AnyHashable: Any]
        let iptc = properties[kCGImagePropertyIPTCDictionary as String] as? [AnyHashable: Any]

        #expect(stringValue(iptc?[kCGImagePropertyIPTCByline as String]) == "作者昵称")
        // JPEG/ImageIO may fold TIFF Artist into IPTC By-line on write, while
        // other containers keep the TIFF dictionary. Either form satisfies the
        // author metadata requirement as long as By-line is present.
        if let tiff {
            #expect(stringValue(tiff[kCGImagePropertyTIFFArtist as String]) == "作者昵称")
        }
    }

    private func stringValue(_ raw: Any?) -> String? {
        if let value = raw as? String {
            return value
        }
        if let values = raw as? [Any] {
            return values.compactMap { $0 as? String }.first
        }
        return nil
    }

    private func writeTestJPEG(to url: URL) throws {
        let colorSpace = CGColorSpaceCreateDeviceRGB()
        let bitmapInfo = CGImageAlphaInfo.premultipliedLast.rawValue
        guard let context = CGContext(
            data: nil,
            width: 2,
            height: 2,
            bitsPerComponent: 8,
            bytesPerRow: 0,
            space: colorSpace,
            bitmapInfo: bitmapInfo
        ) else {
            throw NSError(domain: "MediaMetadataWriterTests", code: 1)
        }
        context.setFillColor(CGColor(red: 0.8, green: 0.2, blue: 0.2, alpha: 1.0))
        context.fill(CGRect(x: 0, y: 0, width: 2, height: 2))
        guard let image = context.makeImage(),
              let destination = CGImageDestinationCreateWithURL(
                  url as CFURL,
                  UTType.jpeg.identifier as CFString,
                  1,
                  nil
              ) else {
            throw NSError(domain: "MediaMetadataWriterTests", code: 2)
        }
        CGImageDestinationAddImage(destination, image, nil)
        guard CGImageDestinationFinalize(destination) else {
            throw NSError(domain: "MediaMetadataWriterTests", code: 3)
        }
    }
}
