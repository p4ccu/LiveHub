import AVFoundation
import CoreGraphics
import CoreMedia
import Darwin
import Foundation
import ImageIO
import UniformTypeIdentifiers

/// The export session is only used by the completion handler of the same
/// export operation; the box keeps the closure Sendable-clean on Swift 5.9.
private final class AVAssetExportSessionBox: @unchecked Sendable {
    let session: AVAssetExportSession

    init(_ session: AVAssetExportSession) {
        self.session = session
    }
}

/// Builds an Apple Live Photo from a still image and a motion video.
///
/// Apple pairs the two resources through a shared content identifier:
/// - still image: `kCGImagePropertyMakerAppleDictionary["17"]`
/// - video: QuickTime metadata `com.apple.quicktime.content.identifier`
/// - video: a `com.apple.quicktime.still-image-time` timed metadata track
///
/// The video is always remuxed to .MOV so PhotoKit accepts it as a paired
/// video, even when the CDN served an .mp4.
struct LiveMaker: Sendable {
    func makeLivePhoto(
        imageURL: URL,
        videoURL: URL,
        outputDirectory: URL,
        baseName: String,
        author: String = ""
    ) async throws -> (image: URL, video: URL) {
        do {
            try FileManager.default.createDirectory(at: outputDirectory, withIntermediateDirectories: true)
        } catch {
            throw LiveHubError.imageProcessing("无法创建临时目录: \(error.localizedDescription)")
        }

        let identifier = UUID().uuidString
        let stillImageURL = FileNaming.uniqueDestination(
            in: outputDirectory,
            baseName: "\(baseName)-still",
            fileExtension: "jpg"
        )
        let motionVideoURL = FileNaming.uniqueDestination(
            in: outputDirectory,
            baseName: "\(baseName)-motion",
            fileExtension: "mov"
        )

        try writeStillImage(
            from: imageURL,
            to: stillImageURL,
            assetIdentifier: identifier,
            author: author
        )
        try await remuxVideo(
            from: videoURL,
            to: motionVideoURL,
            assetIdentifier: identifier,
            author: author
        )

        return (stillImageURL, motionVideoURL)
    }

    /// PhotoKit accepts JPEG/PNG/HEIC directly; convert other formats (WebP,
    /// AVIF, ...) to JPEG before saving a standalone image. Detect by content
    /// rather than by the URL extension, because CDN paths often have none.
    func imageForPhotoLibrary(
        _ imageURL: URL,
        outputDirectory: URL,
        baseName: String,
        author: String = ""
    ) throws -> URL {
        let normalizedAuthor = MediaMetadataWriter.normalizedAuthor(author)
        if let source = CGImageSourceCreateWithURL(imageURL as CFURL, nil),
           let type = CGImageSourceGetType(source) as String?,
           MediaMetadataWriter.supportedImageTypes.contains(type) {
            guard let normalizedAuthor else {
                return imageURL
            }
            try FileManager.default.createDirectory(at: outputDirectory, withIntermediateDirectories: true)
            let fileExtension = MediaMetadataWriter.imageFileExtension(
                forImageType: type,
                fallback: imageURL.pathExtension
            )
            let destination = FileNaming.uniqueDestination(
                in: outputDirectory,
                baseName: baseName,
                fileExtension: fileExtension
            )
            try MediaMetadataWriter.writeImageCopy(
                from: imageURL,
                to: destination,
                author: normalizedAuthor
            )
            return destination
        }

        try FileManager.default.createDirectory(at: outputDirectory, withIntermediateDirectories: true)
        let destination = FileNaming.uniqueDestination(
            in: outputDirectory,
            baseName: baseName,
            fileExtension: "jpg"
        )
        try writeStillImage(
            from: imageURL,
            to: destination,
            assetIdentifier: nil,
            author: author
        )
        return destination
    }

    /// Adds author metadata to a locally saved image while keeping its format.
    /// Formats ImageIO cannot edit are returned unchanged rather than failing
    /// the whole task.
    func imageWithMetadata(
        _ imageURL: URL,
        outputDirectory: URL,
        baseName: String,
        author: String = ""
    ) throws -> URL {
        guard let normalizedAuthor = MediaMetadataWriter.normalizedAuthor(author),
              let source = CGImageSourceCreateWithURL(imageURL as CFURL, nil),
              let type = CGImageSourceGetType(source) as String?,
              MediaMetadataWriter.supportedImageTypes.contains(type) else {
            return imageURL
        }
        try FileManager.default.createDirectory(at: outputDirectory, withIntermediateDirectories: true)
        let fileExtension = MediaMetadataWriter.imageFileExtension(
            forImageType: type,
            fallback: imageURL.pathExtension
        )
        let destination = FileNaming.uniqueDestination(
            in: outputDirectory,
            baseName: baseName,
            fileExtension: fileExtension
        )
        do {
            try MediaMetadataWriter.writeImageCopy(
                from: imageURL,
                to: destination,
                author: normalizedAuthor
            )
            return destination
        } catch {
            try? FileManager.default.removeItem(at: destination)
            return imageURL
        }
    }

    /// Adds QuickTime artist metadata to a standalone video without
    /// re-encoding the video/audio tracks.
    func videoWithAuthorMetadata(
        _ videoURL: URL,
        outputDirectory: URL,
        baseName: String,
        author: String = ""
    ) async throws -> URL {
        guard let normalizedAuthor = MediaMetadataWriter.normalizedAuthor(author) else {
            return videoURL
        }
        try FileManager.default.createDirectory(at: outputDirectory, withIntermediateDirectories: true)

        let fileType: AVFileType
        let fileExtension: String
        switch videoURL.pathExtension.lowercased() {
        case "mov":
            fileType = .mov
            fileExtension = "mov"
        case "m4v":
            fileType = .m4v
            fileExtension = "m4v"
        default:
            fileType = .mp4
            fileExtension = "mp4"
        }

        let destination = FileNaming.uniqueDestination(
            in: outputDirectory,
            baseName: baseName,
            fileExtension: fileExtension
        )
        let asset = AVURLAsset(url: videoURL)
        guard let session = AVAssetExportSession(
            asset: asset,
            presetName: AVAssetExportPresetPassthrough
        ) else {
            throw LiveHubError.videoProcessing("无法创建视频导出会话")
        }
        guard session.supportedFileTypes.contains(where: { $0.rawValue == fileType.rawValue }) else {
            throw LiveHubError.videoProcessing("视频导出不支持目标格式 \(fileExtension)")
        }

        let existingMetadata = try await asset.load(.metadata)
        var metadata = existingMetadata.filter { !MediaMetadataWriter.isArtistMetadata($0) }
        metadata.append(contentsOf: MediaMetadataWriter.videoArtistMetadataItems(author: normalizedAuthor))
        metadata.append(contentsOf: MediaMetadataWriter.videoCaptionMetadataItems(author: normalizedAuthor))
        session.outputURL = destination
        session.outputFileType = fileType
        session.metadata = metadata

        let sessionBox = AVAssetExportSessionBox(session)
        do {
            try await withCheckedThrowingContinuation { (continuation: CheckedContinuation<Void, Error>) in
                session.exportAsynchronously {
                    let exportSession = sessionBox.session
                    switch exportSession.status {
                    case .completed:
                        continuation.resume()
                    case .failed:
                        continuation.resume(throwing: LiveHubError.videoProcessing(
                            exportSession.error?.localizedDescription ?? "导出视频失败"
                        ))
                    case .cancelled:
                        continuation.resume(throwing: LiveHubError.videoProcessing("视频导出已取消"))
                    default:
                        continuation.resume(throwing: LiveHubError.videoProcessing("视频导出未完成"))
                    }
                }
            }
        } catch {
            try? FileManager.default.removeItem(at: destination)
            throw error
        }
        return destination
    }

    private func writeStillImage(
        from sourceURL: URL,
        to destinationURL: URL,
        assetIdentifier: String?,
        author: String = ""
    ) throws {
        guard let source = CGImageSourceCreateWithURL(sourceURL as CFURL, nil) else {
            throw LiveHubError.imageProcessing("无法读取图片 \(sourceURL.lastPathComponent)")
        }

        // Bake orientation into pixels and normalize HEIC/WebP to a plain CGImage.
        let thumbnailOptions: [CFString: Any] = [
            kCGImageSourceCreateThumbnailFromImageAlways: true,
            kCGImageSourceCreateThumbnailWithTransform: true
        ]
        guard let image = CGImageSourceCreateThumbnailAtIndex(
            source,
            0,
            thumbnailOptions as CFDictionary
        ) else {
            throw LiveHubError.imageProcessing("无法解码图片 \(sourceURL.lastPathComponent)")
        }

        // The MakerApple key is exposed as either "17" or 17 depending on the
        // macOS version; try both and verify the result by reading it back.
        let forms: [(label: String, makerApple: [AnyHashable: Any]?)]
        if let assetIdentifier {
            forms = [
                (label: "string", makerApple: ["17": assetIdentifier]),
                (label: "number", makerApple: [17: assetIdentifier])
            ]
        } else {
            forms = [(label: "none", makerApple: nil)]
        }

        var lastError: Error?
        for form in forms {
            try? FileManager.default.removeItem(at: destinationURL)
            do {
                var properties = MediaMetadataWriter.imageProperties(
                    author: author,
                    base: [
                        kCGImageDestinationLossyCompressionQuality as String: 0.95
                    ]
                )
                if let makerApple = form.makerApple {
                    properties[kCGImagePropertyMakerAppleDictionary as String] = makerApple
                }
                guard let destination = CGImageDestinationCreateWithURL(
                    destinationURL as CFURL,
                    UTType.jpeg.identifier as CFString,
                    1,
                    nil
                ) else {
                    throw LiveHubError.imageProcessing("无法创建 JPEG 输出")
                }
                CGImageDestinationAddImage(destination, image, properties as CFDictionary)
                guard CGImageDestinationFinalize(destination) else {
                    throw LiveHubError.imageProcessing("写入 JPEG 失败")
                }
                if let assetIdentifier {
                    guard readMakerAppleIdentifier(destinationURL) == assetIdentifier else {
                        throw LiveHubError.imageProcessing(
                            "写入 MakerApple 后读回校验失败（key: \(form.label)）"
                        )
                    }
                }
                return
            } catch {
                lastError = error
            }
        }

        throw lastError ?? LiveHubError.imageProcessing("无法写入 \(destinationURL.lastPathComponent)")
    }

    private func readMakerAppleIdentifier(_ url: URL) -> String? {
        guard let source = CGImageSourceCreateWithURL(url as CFURL, nil),
              let properties = CGImageSourceCopyPropertiesAtIndex(source, 0, nil) as? [String: Any],
              let makerApple = properties[kCGImagePropertyMakerAppleDictionary as String]
                as? [AnyHashable: Any] else {
            return nil
        }
        if let value = makerApple["17"] as? String {
            return value
        }
        if let value = makerApple[17] as? String {
            return value
        }
        return nil
    }

    private func remuxVideo(
        from sourceURL: URL,
        to destinationURL: URL,
        assetIdentifier: String,
        author: String = ""
    ) async throws {
        let asset = AVURLAsset(url: sourceURL)
        let videoTracks = try await asset.loadTracks(withMediaType: .video)
        guard let videoTrack = videoTracks.first else {
            throw LiveHubError.videoProcessing("视频里没有视频轨")
        }
        let audioTracks = try await asset.loadTracks(withMediaType: .audio)
        let audioTrack = audioTracks.first
        let duration = try await asset.load(.duration)
        let naturalSize = try await videoTrack.load(.naturalSize)
        let preferredTransform = try await videoTrack.load(.preferredTransform)

        try Self.remuxSynchronously(
            asset: asset,
            videoTrack: videoTrack,
            audioTrack: audioTrack,
            duration: duration,
            naturalSize: naturalSize,
            preferredTransform: preferredTransform,
            destinationURL: destinationURL,
            assetIdentifier: assetIdentifier,
            author: author
        )

        // Fail early if the required video/metadata tracks were not written.
        let written = AVURLAsset(url: destinationURL)
        let writtenVideoTracks = try await written.loadTracks(withMediaType: .video)
        guard !writtenVideoTracks.isEmpty else {
            throw LiveHubError.videoProcessing("重写后的 MOV 没有视频轨")
        }
        let writtenMetadataTracks = try await written.loadTracks(withMediaType: .metadata)
        guard !writtenMetadataTracks.isEmpty else {
            throw LiveHubError.videoProcessing("重写后的 MOV 没有 still-image-time 元数据轨")
        }
    }

    private static func remuxSynchronously(
        asset: AVURLAsset,
        videoTrack: AVAssetTrack,
        audioTrack: AVAssetTrack?,
        duration: CMTime,
        naturalSize: CGSize,
        preferredTransform: CGAffineTransform,
        destinationURL: URL,
        assetIdentifier: String,
        author: String = ""
    ) throws {
        let durationSeconds = CMTimeGetSeconds(duration)
        let effectiveSeconds = min(
            (durationSeconds.isFinite && durationSeconds > 0) ? durationSeconds : 1.5,
            3.0
        )
        let stillTime = effectiveSeconds / 2.0

        let reader: AVAssetReader
        let writer: AVAssetWriter
        do {
            reader = try AVAssetReader(asset: asset)
            writer = try AVAssetWriter(outputURL: destinationURL, fileType: .mov)
        } catch {
            throw LiveHubError.videoProcessing("无法创建读写器: \(error.localizedDescription)")
        }

        // Apple Live Photos are about three seconds; mirror the reference
        // worker's TRIM_SECONDS=3 default.
        if durationSeconds > 3.0 {
            reader.timeRange = CMTimeRange(
                start: .zero,
                duration: CMTime(seconds: 3.0, preferredTimescale: 600)
            )
        }

        // Passthrough is unreliable on macOS. Decode to BGRA and re-encode
        // H.264, which is what Photos accepts for a paired video. H.264 requires
        // even dimensions (at least 2 pixels) or encoding fails.
        let pixelWidth = Self.evenDimension(naturalSize.width)
        let pixelHeight = Self.evenDimension(naturalSize.height)
        guard pixelWidth > 0, pixelHeight > 0 else {
            throw LiveHubError.videoProcessing("视频尺寸异常: \(naturalSize)")
        }

        let videoOutput = AVAssetReaderTrackOutput(track: videoTrack, outputSettings: [
            kCVPixelBufferPixelFormatTypeKey as String: kCVPixelFormatType_32BGRA
        ])
        guard reader.canAdd(videoOutput) else {
            throw LiveHubError.videoProcessing("无法添加视频读取输出")
        }
        reader.add(videoOutput)

        let videoInput = AVAssetWriterInput(mediaType: .video, outputSettings: [
            AVVideoCodecKey: AVVideoCodecType.h264,
            AVVideoWidthKey: pixelWidth,
            AVVideoHeightKey: pixelHeight,
            AVVideoCompressionPropertiesKey: [
                AVVideoAverageBitRateKey: 8_000_000,
                AVVideoProfileLevelKey: AVVideoProfileLevelH264HighAutoLevel
            ]
        ])
        videoInput.expectsMediaDataInRealTime = false
        videoInput.transform = preferredTransform
        guard writer.canAdd(videoInput) else {
            throw LiveHubError.videoProcessing("无法添加视频写入输入")
        }
        writer.add(videoInput)

        var pending: [(output: AVAssetReaderTrackOutput, input: AVAssetWriterInput)] = [
            (videoOutput, videoInput)
        ]

        // Preserve the source audio track when present (XHS web Live Photo
        // motion is usually silent, so this is often skipped).
        if let audioTrack {
            // The reader and writer MUST agree on sample rate and channel count.
            // Douyin Live Photo audio is usually 48 kHz stereo; explicitly
            // downmixing to the same 44.1 kHz stereo format on both sides avoids
            // AAC writer failures caused by mismatched PCM buffers.
            let audioOutput = AVAssetReaderTrackOutput(track: audioTrack, outputSettings: [
                AVFormatIDKey: kAudioFormatLinearPCM,
                AVSampleRateKey: 44100.0,
                AVNumberOfChannelsKey: 2,
                AVLinearPCMBitDepthKey: 16,
                AVLinearPCMIsFloatKey: false,
                AVLinearPCMIsBigEndianKey: false,
                AVLinearPCMIsNonInterleaved: false
            ])
            let audioInput = AVAssetWriterInput(mediaType: .audio, outputSettings: [
                AVFormatIDKey: kAudioFormatMPEG4AAC,
                AVSampleRateKey: 44100.0,
                AVNumberOfChannelsKey: 2,
                AVEncoderBitRateKey: 128_000
            ])
            audioInput.expectsMediaDataInRealTime = false
            if reader.canAdd(audioOutput) && writer.canAdd(audioInput) {
                reader.add(audioOutput)
                writer.add(audioInput)
                pending.append((audioOutput, audioInput))
            }
        }

        let identifierItem = AVMutableMetadataItem()
        identifierItem.keySpace = AVMetadataKeySpace.quickTimeMetadata
        identifierItem.key = "com.apple.quicktime.content.identifier" as NSString
        identifierItem.value = assetIdentifier as NSString
        var movieMetadata: [AVMetadataItem] = [identifierItem]
        movieMetadata.append(contentsOf: MediaMetadataWriter.videoArtistMetadataItems(author: author))
        movieMetadata.append(contentsOf: MediaMetadataWriter.videoCaptionMetadataItems(author: author))
        writer.metadata = movieMetadata

        let metadataInput = try makeStillImageTimeInput()
        metadataInput.expectsMediaDataInRealTime = false
        guard writer.canAdd(metadataInput) else {
            throw LiveHubError.videoProcessing("无法写入实况元数据轨道")
        }
        writer.add(metadataInput)
        let metadataAdaptor = AVAssetWriterInputMetadataAdaptor(assetWriterInput: metadataInput)

        guard writer.startWriting() else {
            throw LiveHubError.videoProcessing(
                writer.error?.localizedDescription ?? "AVAssetWriter 启动失败"
            )
        }
        writer.startSession(atSourceTime: .zero)

        guard reader.startReading() else {
            throw LiveHubError.videoProcessing(
                reader.error?.localizedDescription ?? "AVAssetReader 启动失败"
            )
        }

        let stillImageTime = AVMutableMetadataItem()
        stillImageTime.keySpace = AVMetadataKeySpace(rawValue: "mdta")
        stillImageTime.key = "com.apple.quicktime.still-image-time" as NSString
        stillImageTime.value = NSNumber(value: 0)
        stillImageTime.dataType = "com.apple.metadata.datatype.int8"
        let range = CMTimeRange(
            start: CMTime(seconds: stillTime, preferredTimescale: 600),
            duration: CMTime(value: 1, timescale: 600)
        )
        let metadataItems: [AVMetadataItem] = [stillImageTime]
        let group = AVTimedMetadataGroup(items: metadataItems, timeRange: range)
        guard metadataAdaptor.append(group) else {
            throw LiveHubError.videoProcessing("追加 still-image-time 元数据失败")
        }
        metadataInput.markAsFinished()

        var waitRounds = 0
        while !pending.isEmpty {
            if writer.status == .failed {
                throw LiveHubError.videoProcessing(
                    writer.error?.localizedDescription ?? "写入视频失败"
                )
            }
            var progressed = false
            var waiting = false
            var index = pending.count - 1
            while index >= 0 {
                let pair = pending[index]
                if pair.input.isReadyForMoreMediaData {
                    if let sampleBuffer = pair.output.copyNextSampleBuffer() {
                        if !pair.input.append(sampleBuffer) {
                            throw LiveHubError.videoProcessing(
                                writer.error?.localizedDescription ?? "追加视频样本失败"
                            )
                        }
                        progressed = true
                    } else {
                        pair.input.markAsFinished()
                        pending.remove(at: index)
                        progressed = true
                    }
                } else {
                    waiting = true
                }
                index -= 1
            }
            if !progressed && waiting {
                _ = usleep(2_000)
                waitRounds += 1
                if waitRounds > 30_000 {
                    throw LiveHubError.videoProcessing("重写视频超时")
                }
            }
        }

        if reader.status == .failed {
            throw LiveHubError.videoProcessing(
                reader.error?.localizedDescription ?? "读取视频失败"
            )
        }

        let semaphore = DispatchSemaphore(value: 0)
        writer.finishWriting {
            semaphore.signal()
        }
        semaphore.wait()

        guard writer.status == .completed else {
            throw LiveHubError.videoProcessing(
                writer.error?.localizedDescription ?? "封装 MOV 失败"
            )
        }
    }

    private static func evenDimension(_ value: CGFloat) -> Int {
        let rounded = max(2, Int(value.rounded()))
        return rounded % 2 == 0 ? rounded : rounded - 1
    }

    private static func makeStillImageTimeInput() throws -> AVAssetWriterInput {
        let specifications: [String: Any] = [
            kCMMetadataFormatDescriptionMetadataSpecificationKey_Identifier as String:
                "mdta/com.apple.quicktime.still-image-time",
            kCMMetadataFormatDescriptionMetadataSpecificationKey_DataType as String:
                "com.apple.metadata.datatype.int8"
        ]
        var formatDescription: CMFormatDescription?
        let status = CMMetadataFormatDescriptionCreateWithMetadataSpecifications(
            allocator: kCFAllocatorDefault,
            metadataType: kCMMetadataFormatType_Boxed,
            metadataSpecifications: [specifications] as CFArray,
            formatDescriptionOut: &formatDescription
        )
        guard status == noErr, let formatDescription else {
            throw LiveHubError.videoProcessing("无法创建 still-image-time 元数据格式")
        }
        return AVAssetWriterInput(
            mediaType: .metadata,
            outputSettings: nil,
            sourceFormatHint: formatDescription
        )
    }

}
