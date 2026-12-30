import Combine
import Foundation

@MainActor
final class ConfigViewModel: ObservableObject {
    @Published var draft: StoredConfig
    @Published var revealToken = false
    @Published var loadError: String?
    @Published var saveError: String?
    @Published var saveMessage: String?
    @Published var isSaving = false

    init(environment: [String: String] = ProcessInfo.processInfo.environment) {
        draft = StoredConfig.fromEnvironment(environment)
    }

    func loadDraft() {
        saveError = nil
        saveMessage = nil
        do {
            draft = try ConfigurationStore.loadMerged(
                environment: ProcessInfo.processInfo.environment
            )
            loadError = nil
        } catch {
            draft = StoredConfig.fromEnvironment(ProcessInfo.processInfo.environment)
            loadError = "现有 config.json 无法读取，已显示环境变量默认值：\(error.localizedDescription)"
        }
    }

    func apply(service: ServiceController) {
        saveError = nil
        saveMessage = nil
        let validated: StoredConfig
        do {
            validated = try draft.validated()
            try ConfigurationStore.save(validated)
        } catch {
            saveError = error.localizedDescription
            return
        }
        draft = validated
        isSaving = true
        Task { @MainActor [weak self] in
            guard let self else { return }
            await service.restart()
            self.isSaving = false
            if case .failed(let message) = service.state {
                self.saveMessage = "配置已保存，但服务启动失败：\(message)"
            } else {
                self.saveMessage = "配置已保存并应用，内置服务已重启"
            }
        }
    }
}
