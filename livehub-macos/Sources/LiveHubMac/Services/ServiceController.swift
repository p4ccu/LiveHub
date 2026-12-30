import Combine
import Foundation
import Vapor

/// Owns the in-process Vapor server so the menu bar app can start, stop and
/// restart it when the user applies new settings from the SwiftUI console.
@MainActor
final class ServiceController: ObservableObject {
    enum State: Equatable {
        case stopped
        case starting
        case running
        case stopping
        case failed(String)

        var title: String {
            switch self {
            case .stopped: return "已停止"
            case .starting: return "正在启动"
            case .running: return "运行中"
            case .stopping: return "正在停止"
            case .failed(let message): return "启动失败：\(message)"
            }
        }

        var menuTitle: String {
            switch self {
            case .stopped: return "服务：已停止"
            case .starting: return "服务：正在启动"
            case .running: return "服务：运行中"
            case .stopping: return "服务：正在停止"
            case .failed(let message): return "服务：启动失败（\(message)）"
            }
        }
    }

    static let shared = ServiceController()

    @Published private(set) var state: State = .stopped
    @Published private(set) var activeConfig: AppConfig?

    private var application: Application?
    private var serverTask: Task<Void, Never>?

    private init() {}

    func start() {
        guard serverTask == nil else {
            return
        }
        do {
            let config = try AppConfig.load()
            launchServer(config)
        } catch {
            state = .failed(error.localizedDescription)
            AppLog.error("服务配置加载失败：\(error.localizedDescription)")
        }
    }

    func stop() async {
        guard let task = serverTask else {
            return
        }
        AppLog.info("正在停止服务")
        state = .stopping
        application?.running?.stop()
        task.cancel()
        await task.value
        serverTask = nil
        application = nil
        activeConfig = nil
        state = .stopped
        AppLog.info("服务已停止")
    }

    func restart() async {
        AppLog.info("正在重启服务")
        await stop()
        start()
    }

    /// Best-effort shutdown used from NSApplicationDelegate applicationWillTerminate.
    func terminate() {
        application?.running?.stop()
        serverTask?.cancel()
    }

    private func launchServer(_ config: AppConfig) {
        state = .starting
        activeConfig = config
        AppLog.info("服务启动中：http://\(config.hostname):\(config.port)")
        let restartHandler: @Sendable () -> Void = {
            Task { @MainActor in
                try? await Task.sleep(nanoseconds: 400_000_000)
                await ServiceController.shared.restart()
            }
        }
        serverTask = Task { @MainActor [weak self] in
            guard let self else {
                return
            }
            do {
                let environment = try Environment.detect()
                let app = try await Application.make(environment)
                self.application = app
                do {
                    try configure(app, config: config, onRestart: restartHandler)
                } catch {
                    try? await app.asyncShutdown()
                    self.application = nil
                    throw error
                }
                self.state = .running
                AppLog.info("服务已启动：http://\(config.hostname):\(config.port)")
                try await app.execute()
                try? await app.asyncShutdown()
                if self.application === app {
                    self.application = nil
                }
                self.activeConfig = nil
                if case .stopping = self.state {
                    self.state = .stopped
                } else if case .running = self.state {
                    self.state = .stopped
                }
            } catch {
                self.application = nil
                self.activeConfig = nil
                self.state = .failed(error.localizedDescription)
                AppLog.error("服务启动失败：\(error.localizedDescription)")
            }
            self.serverTask = nil
        }
    }
}
