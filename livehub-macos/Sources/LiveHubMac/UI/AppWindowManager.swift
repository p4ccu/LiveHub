import AppKit
import SwiftUI

/// A lazily-created AppKit window hosting the SwiftUI configuration console.
/// Using an explicit window keeps the agent as a menu bar app (LSUIElement):
/// no window pops up when launchd starts it, while double-clicking the app or
/// choosing the menu bar item opens the console.
@MainActor
final class AppWindowManager {
    static let shared = AppWindowManager()

    private var window: NSWindow?

    func show(service: ServiceController) {
        if window == nil {
            let hosting = NSHostingController(rootView: ConfigView(service: service))
            let panel = NSWindow(contentViewController: hosting)
            panel.title = "LiveHub 控制台"
            panel.styleMask = [.titled, .closable, .miniaturizable, .resizable]
            panel.titlebarAppearsTransparent = true
            panel.isMovableByWindowBackground = true
            panel.isReleasedWhenClosed = false
            panel.setContentSize(NSSize(width: 780, height: 700))
            panel.minSize = NSSize(width: 700, height: 580)
            panel.center()
            window = panel
        }
        NSApp.activate(ignoringOtherApps: true)
        window?.makeKeyAndOrderFront(nil)
    }
}
