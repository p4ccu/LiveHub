import AppKit
import SwiftUI
import Vapor

@main
struct LiveHubMacApp: App {
    @NSApplicationDelegateAdaptor(LiveHubAppDelegate.self) private var appDelegate
    @StateObject private var service = ServiceController.shared

    init() {
        do {
            var environment = try Environment.detect()
            try LoggingSystem.bootstrap(from: &environment)
        } catch {
            // Vapor will fall back to its default logging configuration.
        }
    }

    var body: some Scene {
        MenuBarExtra("LiveHub", systemImage: "sparkles") {
            Button {
                AppWindowManager.shared.show(service: service)
            } label: {
                Label("打开 LiveHub 控制台…", systemImage: "gearshape")
            }
            Divider()
            Text(service.state.menuTitle)
            Divider()
            Button("退出 LiveHub") {
                NSApp.terminate(nil)
            }
        }
        .menuBarExtraStyle(.menu)
    }
}

@MainActor
final class LiveHubAppDelegate: NSObject, NSApplicationDelegate {
    func applicationDidFinishLaunching(_ notification: Notification) {
        ServiceController.shared.start()
    }

    func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows flag: Bool) -> Bool {
        if !flag {
            AppWindowManager.shared.show(service: ServiceController.shared)
        }
        return true
    }

    func applicationWillTerminate(_ notification: Notification) {
        ServiceController.shared.terminate()
    }
}
