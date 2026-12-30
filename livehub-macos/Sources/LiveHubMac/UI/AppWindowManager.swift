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
                width: min(920, fittedSize.width),
                height: min(620, fittedSize.height)
            )
            centerOnScreen(panel)
            window = panel
        }
        if let window {
            centerOnScreen(window)
        }
        NSApp.activate(ignoringOtherApps: true)
        window?.makeKeyAndOrderFront(nil)
    }

    /// Centers the console on the active screen's visible area every time it
    /// opens, accounting for menu bar and Dock.
    private func centerOnScreen(_ panel: NSWindow) {
        guard let visible = (NSScreen.main ?? NSScreen.screens.first)?.visibleFrame else {
            panel.center()
            return
        }
        let size = panel.frame.size
        let origin = NSPoint(
            x: visible.midX - size.width / 2,
            y: visible.midY - size.height / 2
        )
        panel.setFrameOrigin(origin)
    }

    /// Default content size that fits the console plus its right-side log
    /// column without a scrollbar, clamped to the current screen.
    private static func fittedContentSize() -> NSSize {
        let preferred = NSSize(width: 1120, height: 760)
        guard let visible = (NSScreen.main ?? NSScreen.screens.first)?.visibleFrame else {
            return preferred
        }
        return NSSize(
            width: min(preferred.width, max(900, visible.width - 40)),
            height: min(preferred.height, max(620, visible.height - 60))
        )
    }
}
