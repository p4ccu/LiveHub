import AVFoundation
import CoreGraphics
import Foundation
import ImageIO
import UniformTypeIdentifiers

/// Writes creator/author metadata into media files before they are moved to
/// the save directory or imported through PhotoKit. PhotoKit has no public API
/// for setting the author directly, so embedded metadata is used instead.
enum MediaMetadataWriter {
    static let supportedImageTypes: Set<String> = [
        UTType.jpeg.identifier,
        UTType.png.identifier,
        UTType.heic.identifier,
        UTType.heif.identifier
    ]

    static func normalizedAuthor(_ raw: String?) -> String? {
        guard let value = raw?.trimmingCharacters(in: .whitespacesAndNewlines),
              !value.isEmpty else {
            return nil
        }
        return value
    }

    /// Adds EXIF/TIFF Artist and IPTC By-line while preserving any existing
    /// metadata dictionaries supplied in `base`.
    static func imageProperties(author: String?, base: [String: Any] = [:]) -> [String: Any] {
        var properties = base
        guard let author = normalizedAuthor(author) else {
            return properties
        }

        var tiff = (properties[kCGImagePropertyTIFFDictionary as String] as? [String: Any]) ?? [:]
        tiff[kCGImagePropertyTIFFArtist as String] = author
        properties[kCGImagePropertyTIFFDictionary as String] = tiff

        var iptc = (properties[kCGImagePropertyIPTCDictionary as String] as? [String: Any]) ?? [:]
        iptc[kCGImagePropertyIPTCByline as String] = author
        iptc[kCGImagePropertyIPTCKeywords as String] = [author]
        iptc[kCGImagePropertyIPTCCaptionAbstract as String] = "作者：\(author)"
        properties[kCGImagePropertyIPTCDictionary as String] = iptc

        return properties
    }

    /// Copies image data to a new file with author metadata embedded, keeping
    /// the source image format and existing metadata where possible.
    static func writeImageCopy(from sourceURL: URL, to destinationURL: URL, author: String?) throws {
        guard let source = CGImageSourceCreateWithURL(sourceURL as CFURL, nil),
              let type = CGImageSourceGetType(source) as String? else {
            throw LiveHubError.imageProcessing("无法读取图片 \(sourceURL.lastPathComponent)")
        }
        let existing = (CGImageSourceCopyPropertiesAtIndex(source, 0, nil) as? [String: Any]) ?? [:]
        let properties = imageProperties(author: author, base: existing)
        try? FileManager.default.removeItem(at: destinationURL)
        guard let destination = CGImageDestinationCreateWithURL(
            destinationURL as CFURL,
            type as CFString,
            1,
            nil
        ) else {
            throw LiveHubError.imageProcessing("无法创建图片输出 \(destinationURL.lastPathComponent)")
        }
        CGImageDestinationAddImageFromSource(destination, source, 0, properties as CFDictionary)
        guard CGImageDestinationFinalize(destination) else {
            try? FileManager.default.removeItem(at: destinationURL)
            throw LiveHubError.imageProcessing("写入图片元数据失败 \(destinationURL.lastPathComponent)")
        }
    }

    private static let quickTimeArtistKey = "com.apple.quicktime.artist"
    private static let quickTimeCommentKey = "com.apple.quicktime.comment"

    static func videoArtistMetadataItems(author: String?) -> [AVMetadataItem] {
        guard let author = normalizedAuthor(author) else {
            return []
        }
        let item = AVMutableMetadataItem()
        item.keySpace = .quickTimeMetadata
        item.key = quickTimeArtistKey as NSString
        item.value = author as NSString
        return [item]
    }

    static func videoCaptionMetadataItems(author: String?) -> [AVMetadataItem] {
        guard let author = normalizedAuthor(author) else {
            return []
        }
        let item = AVMutableMetadataItem()
        item.keySpace = .quickTimeMetadata
        item.key = quickTimeCommentKey as NSString
        item.value = "作者：\(author)" as NSString
        return [item]
    }

    static func isArtistMetadata(_ item: AVMetadataItem) -> Bool {
        guard let key = item.key as? String else {
            return false
        }
        return key == quickTimeArtistKey || key == quickTimeCommentKey
    }

    static func imageFileExtension(forImageType type: String, fallback: String) -> String {
        switch type {
        case UTType.jpeg.identifier:
            return "jpg"
        case UTType.png.identifier:
            return "png"
        case UTType.heic.identifier:
            return "heic"
        case UTType.heif.identifier:
            return "heif"
        default:
            return fallback.isEmpty ? "jpg" : fallback
        }
    }
}
