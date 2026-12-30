import Foundation
import Photos

/// Carries the newly created album identifier out of the synchronous
/// performChanges block without relying on an immediate title re-fetch.
private final class PhotoAlbumIdentifierBox: @unchecked Sendable {
    var value: String?
}

/// Writes downloaded media into the system Photos library through PhotoKit.
/// An actor so concurrent tasks cannot race album creation or authorization.
actor PhotoSaver {
    func saveImage(at imageURL: URL, albumName: String, author: String = "") async throws {
        try await ensureAuthorization()
        let albumIdentifier = try await ensureAlbumIdentifier(named: albumName)

        do {
            try await PHPhotoLibrary.shared().performChanges {
                let request = PHAssetCreationRequest.forAsset()
                let options = PHAssetResourceCreationOptions()
                options.originalFilename = imageURL.lastPathComponent
                request.addResource(with: .photo, fileURL: imageURL, options: options)
                Self.applyAuthorMetadata(author, to: request)
                Self.addToAlbum(request.placeholderForCreatedAsset, albumIdentifier: albumIdentifier)
            }
        } catch {
            throw LiveHubError.photoLibraryFailure(error.localizedDescription)
        }
    }

    func saveVideo(at videoURL: URL, albumName: String, author: String = "") async throws {
        try await ensureAuthorization()
        let albumIdentifier = try await ensureAlbumIdentifier(named: albumName)

        do {
            try await PHPhotoLibrary.shared().performChanges {
                let request = PHAssetCreationRequest.forAsset()
                let options = PHAssetResourceCreationOptions()
                options.originalFilename = videoURL.lastPathComponent
                request.addResource(with: .video, fileURL: videoURL, options: options)
                Self.applyAuthorMetadata(author, to: request)
                Self.addToAlbum(request.placeholderForCreatedAsset, albumIdentifier: albumIdentifier)
            }
        } catch {
            throw LiveHubError.photoLibraryFailure(error.localizedDescription)
        }
    }

    func saveLivePhoto(
        imageURL: URL,
        videoURL: URL,
        albumName: String,
        author: String = ""
    ) async throws {
        try await ensureAuthorization()
        let albumIdentifier = try await ensureAlbumIdentifier(named: albumName)

        do {
            try await PHPhotoLibrary.shared().performChanges {
                let request = PHAssetCreationRequest.forAsset()

                let imageOptions = PHAssetResourceCreationOptions()
                imageOptions.originalFilename = imageURL.lastPathComponent
                request.addResource(with: .photo, fileURL: imageURL, options: imageOptions)

                let videoOptions = PHAssetResourceCreationOptions()
                videoOptions.originalFilename = videoURL.lastPathComponent
                request.addResource(with: .pairedVideo, fileURL: videoURL, options: videoOptions)

                Self.applyAuthorMetadata(author, to: request)
                Self.addToAlbum(request.placeholderForCreatedAsset, albumIdentifier: albumIdentifier)
            }
        } catch {
            throw LiveHubError.photoLibraryFailure(error.localizedDescription)
        }
    }

    /// Photos 27+ exposes a real caption and keyword field, which is what the
    /// Photos app can display and search. Older systems keep the embedded
    /// IPTC/QuickTime metadata only.
    private static func applyAuthorMetadata(_ author: String, to request: PHAssetCreationRequest) {
        let normalized = author.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !normalized.isEmpty else {
            return
        }
        if #available(macOS 27.0, *) {
            request.caption = "作者：\(normalized)"
            request.addKeyword(normalized)
        }
    }

    private func ensureAuthorization() async throws {
        switch PHPhotoLibrary.authorizationStatus(for: .readWrite) {
        case .authorized, .limited:
            return
        case .notDetermined:
            let status: PHAuthorizationStatus = await withCheckedContinuation {
                (continuation: CheckedContinuation<PHAuthorizationStatus, Never>) in
                PHPhotoLibrary.requestAuthorization(for: .readWrite) { newStatus in
                    continuation.resume(returning: newStatus)
                }
            }
            guard status == .authorized || status == .limited else {
                throw LiveHubError.photoLibraryDenied
            }
        default:
            throw LiveHubError.photoLibraryDenied
        }
    }

    private func ensureAlbumIdentifier(named name: String) async throws -> String {
        let trimmed = name.trimmingCharacters(in: .whitespacesAndNewlines)
        let title = trimmed.isEmpty ? "LiveHub" : trimmed

        if let existing = fetchAlbum(named: title) {
            return existing.localIdentifier
        }

        let box = PhotoAlbumIdentifierBox()
        do {
            try await PHPhotoLibrary.shared().performChanges {
                let request = PHAssetCollectionChangeRequest
                    .creationRequestForAssetCollection(withTitle: title)
                box.value = request.placeholderForCreatedAssetCollection.localIdentifier
            }
        } catch {
            throw LiveHubError.photoLibraryFailure("创建相册失败: \(error.localizedDescription)")
        }

        guard let identifier = box.value, !identifier.isEmpty else {
            throw LiveHubError.photoLibraryFailure("无法获取新建相册 \(title) 的标识")
        }
        return identifier
    }

    private func fetchAlbum(named title: String) -> PHAssetCollection? {
        let options = PHFetchOptions()
        options.predicate = NSPredicate(format: "title == %@", title)
        let result = PHAssetCollection.fetchAssetCollections(with: .album, subtype: .any, options: options)
        return result.firstObject
    }

    private static func addToAlbum(_ placeholder: PHObjectPlaceholder?, albumIdentifier: String) {
        guard let placeholder,
              let album = PHAssetCollection
                .fetchAssetCollections(withLocalIdentifiers: [albumIdentifier], options: nil)
                .firstObject,
              let change = PHAssetCollectionChangeRequest(for: album) else {
            return
        }
        change.addAssets([placeholder] as NSArray)
    }
}
