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
            let fittedSize = Self.fittedContentSize()
            panel.setContentSize(fittedSize)
            panel.minSize = NSSize(
                width: min(720, fittedSize.width),
                height: min(620, fittedSize.height)
            )
            panel.center()
            window = panel
        }
        NSApp.activate(ignoringOtherApps: true)
        window?.makeKeyAndOrderFront(nil)
    }

    /// Default content size that fits the compact console without a scrollbar,
    /// clamped to the current screen so small displays stay usable.
    private static func fittedContentSize() -> NSSize {
        let preferred = NSSize(width: 800, height: 740)
        guard let visible = (NSScreen.main ?? NSScreen.screens.first)?.visibleFrame else {
            return preferred
        }
        return NSSize(
            width: min(preferred.width, max(720, visible.width - 40)),
            height: min(preferred.height, max(620, visible.height - 60))
        )
    }
}
