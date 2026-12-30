import Foundation
import Testing
@testable import LiveHubMac

@Suite("AppLogStore")
struct AppLogStoreTests {
    @Test func snapshotIsBoundedToCapacity() {
        let store = AppLogStore(maxEntries: 3)
        store.append(level: .info, message: "one")
        store.append(level: .warn, message: "two")
        store.append(level: .error, message: "three")
        store.append(level: .info, message: "four")

        let entries = store.snapshot(limit: 10)
        #expect(entries.count == 3)
        #expect(entries.map(\.message) == ["two", "three", "four"])
        #expect(store.snapshot(limit: 2).map(\.message) == ["three", "four"])
    }

    @Test func clearRemovesEntries() {
        let store = AppLogStore(maxEntries: 10)
        store.append(level: .info, message: "hello")
        store.clear()
        #expect(store.snapshot().isEmpty)
    }

    @Test func webAdminPageContainsManagementSections() {
        let html = WebAdminPage.html
        #expect(html.contains("/api/v1/admin/status"))
        #expect(html.contains("服务日志"))
        #expect(html.contains("最近任务"))
        #expect(html.contains("保存并重启服务"))
        // Port fields are rendered as raw decimal strings, without grouping.
        #expect(html.contains("String(s.port)"))
        #expect(!html.contains("toLocaleString()"))
    }
}
