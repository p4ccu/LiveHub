import Combine
import Foundation

enum AppLogLevel: String, Sendable {
    case info
    case warn
    case error
}

struct AppLogEntry: Identifiable, Codable, Sendable {
    let id: String
    let timestamp: Double
    let level: String
    let message: String

    init(level: AppLogLevel, message: String, date: Date = Date()) {
        self.id = UUID().uuidString
        self.timestamp = date.timeIntervalSince1970
        self.level = level.rawValue
        self.message = message
    }

    init(id: String, timestamp: Double, level: String, message: String) {
        self.id = id
        self.timestamp = timestamp
        self.level = level
        self.message = message
    }

    var date: Date {
        Date(timeIntervalSince1970: timestamp)
    }
}

/// Bounded in-memory log used by the SwiftUI console and the web admin page.
/// Writes are lock-protected so Vapor/background tasks can log safely; the
/// published copy is refreshed on the main queue for SwiftUI.
final class AppLogStore: ObservableObject, @unchecked Sendable {
    static let shared = AppLogStore()

    @Published private(set) var entries: [AppLogEntry] = []

    private let lock = NSLock()
    private var storage: [AppLogEntry] = []
    private let maxEntries: Int

    init(maxEntries: Int = 500) {
        self.maxEntries = max(1, maxEntries)
    }

    func append(level: AppLogLevel, message: String) {
        let entry = AppLogEntry(level: level, message: message)
        lock.lock()
        storage.append(entry)
        if storage.count > maxEntries {
            storage.removeFirst(storage.count - maxEntries)
        }
        lock.unlock()

        DispatchQueue.main.async { [weak self] in
            guard let self else {
                return
            }
            self.entries = self.snapshot(limit: self.maxEntries)
        }
    }

    func snapshot(limit: Int = 200) -> [AppLogEntry] {
        lock.lock()
        defer { lock.unlock() }
        let bounded = max(1, min(limit, maxEntries))
        return Array(storage.suffix(bounded))
    }

    func clear() {
        lock.lock()
        storage.removeAll()
        lock.unlock()
        DispatchQueue.main.async { [weak self] in
            self?.entries = []
        }
    }
}

/// Lightweight synchronous entry point usable from any actor/task.
enum AppLog {
    static func info(_ message: String) {
        AppLogStore.shared.append(level: .info, message: message)
    }

    static func warn(_ message: String) {
        AppLogStore.shared.append(level: .warn, message: message)
    }

    static func error(_ message: String) {
        AppLogStore.shared.append(level: .error, message: message)
    }
}
