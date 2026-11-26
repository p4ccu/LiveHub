import Foundation

enum FileNaming {
    /// Removes path separators and characters that Finder/APFS dislike.
    static func sanitized(_ raw: String, maxLength: Int = 60) -> String {
        let invalid = CharacterSet(charactersIn: "/\\:*?\"<>|")
            .union(.newlines)
            .union(.controlCharacters)
        let pieces = raw.components(separatedBy: invalid).filter { !$0.isEmpty }
        var value = pieces.joined(separator: "_")
            .trimmingCharacters(in: .whitespacesAndNewlines)
            .trimmingCharacters(in: CharacterSet(charactersIn: ". "))
        if value.isEmpty || value == "." || value == ".." {
            value = "LiveHub"
        }
        if value.count > maxLength {
            value = String(value.prefix(maxLength))
                .trimmingCharacters(in: CharacterSet(charactersIn: ". "))
        }
        if value.isEmpty {
            value = "LiveHub"
        }
        return value
    }

    /// Returns a non-existing destination, appending -2, -3, ... on collision.
    static func uniqueDestination(in directory: URL, baseName: String, fileExtension: String) -> URL {
        let stem = sanitized(baseName)
        let suffix = fileExtension.isEmpty ? "" : ".\(fileExtension.lowercased())"
        var candidate = directory.appendingPathComponent(stem + suffix, isDirectory: false)
        var counter = 2
        while FileManager.default.fileExists(atPath: candidate.path) {
            candidate = directory.appendingPathComponent("\(stem)-\(counter)\(suffix)", isDirectory: false)
            counter += 1
        }
        return candidate
    }

    /// Moves a workspace file into the user's save directory without overwriting.
    static func move(_ file: URL, into directory: URL, preferredBaseName: String? = nil) throws {
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
        let destination = uniqueDestination(
            in: directory,
            baseName: preferredBaseName ?? file.deletingPathExtension().lastPathComponent,
            fileExtension: file.pathExtension
        )
        try FileManager.default.moveItem(at: file, to: destination)
    }
}
