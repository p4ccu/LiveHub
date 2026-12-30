import AppKit
import Combine
import SwiftUI

/// Native SwiftUI control console for configuring the local LiveHub agent.
/// Uses Liquid Glass on macOS 26+ with an ultra-thin material fallback.
struct ConfigView: View {
    @ObservedObject var service: ServiceController
    @ObservedObject private var logStore = AppLogStore.shared
    @StateObject private var model = ConfigViewModel()

    init(service: ServiceController) {
        self.service = service
    }

    var body: some View {
        ZStack {
            background
            VStack(alignment: .leading, spacing: 12) {
                header
                HStack(alignment: .top, spacing: 14) {
                    ScrollView(.vertical, showsIndicators: false) {
                        VStack(alignment: .leading, spacing: 12) {
                            cards
                            if let loadError = model.loadError {
                                notice(loadError, systemImage: "exclamationmark.triangle.fill", color: .orange)
                            }
                            if let saveError = model.saveError {
                                notice(saveError, systemImage: "xmark.octagon.fill", color: .red)
                            }
                            if let saveMessage = model.saveMessage {
                                notice(saveMessage, systemImage: "checkmark.circle.fill", color: .green)
                            }
                            footer
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                    }
                    .scrollIndicators(.never)
                    .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)

                    logPanel
                        .frame(width: 286)
                        .frame(maxHeight: .infinity, alignment: .topLeading)
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
            }
            .padding(18)
        }
        .frame(minWidth: 920, minHeight: 620)
        .onAppear { model.loadDraft() }
    }

    private var background: some View {
        ZStack {
            Color(nsColor: .windowBackgroundColor)
            LinearGradient(
                colors: [Color.accentColor.opacity(0.20), .blue.opacity(0.08), .clear],
                startPoint: .topLeading,
                endPoint: .bottomTrailing
            )
        }
        .ignoresSafeArea()
    }

    private var header: some View {
        HStack(spacing: 16) {
            BrandLogo(size: 62)

            VStack(alignment: .leading, spacing: 3) {
                Text("LiveHub")
                    .font(.system(size: 30, weight: .bold, design: .rounded))
                Text("实况照片与媒体自动化中枢")
                    .font(.subheadline)
                    .foregroundStyle(.secondary)
            }

            Spacer(minLength: 12)

            HStack(spacing: 8) {
                Circle().fill(statusColor).frame(width: 9, height: 9)
                Text(verbatim: service.state.title)
                    .font(.callout.weight(.semibold))
                    .lineLimit(2)
            }
            .padding(.horizontal, 14)
            .padding(.vertical, 9)
            .liveHubGlass(in: Capsule())
        }
    }

    @ViewBuilder
    private var cards: some View {
        if #available(macOS 26.0, *) {
            GlassEffectContainer(spacing: 12) {
                VStack(spacing: 12) {
                    statusCard
                    connectionCard
                    storageCard
                }
            }
        } else {
            VStack(spacing: 12) {
                statusCard
                connectionCard
                storageCard
            }
        }
    }

    private var statusCard: some View {
        card(title: "服务状态", systemImage: "waveform.path.ecg") {
            HStack(spacing: 12) {
                VStack(alignment: .leading, spacing: 4) {
                    Text("内置 Vapor 服务").font(.callout.weight(.medium))
                    if let config = service.activeConfig {
                        Text(verbatim: "http://\(config.hostname):\(String(config.port))")
                            .font(.system(.callout, design: .monospaced))
                            .foregroundStyle(.secondary)
                    } else {
                        Text("尚未启动").font(.callout).foregroundStyle(.secondary)
                    }
                }
                Spacer()
                Button { openSaveDirectory() } label: {
                    Label("保存目录", systemImage: "folder")
                }
                .modifier(LiveHubGlassButtonModifier())
                Button { openLogDirectory() } label: {
                    Label("日志目录", systemImage: "doc.text")
                }
                .modifier(LiveHubGlassButtonModifier())
            }
            Text("配置文件：~/Library/Application Support/LiveHub/config.json（权限 0600；文件值优先于 launchd 环境变量）")
                .font(.caption)
                .foregroundStyle(.secondary)
        }
    }

    private var connectionCard: some View {
        card(title: "连接与鉴权", systemImage: "key.horizontal") {
            fieldRow("监听地址", hint: "默认 0.0.0.0；仅本机可改为 127.0.0.1") {
                TextField("0.0.0.0", text: $model.draft.hostname)
                    .liveHubField()
                    .frame(width: 220)
            }
            fieldRow("服务端口", hint: "Router 的 LIVEHUB_MACOS_ENDPOINT 使用此端口") {
                TextField("9090", value: $model.draft.port, format: .number.grouping(.never))
                    .liveHubField()
                    .frame(width: 120)
            }
            fieldRow("访问令牌", hint: "必须与 Router 的 LIVEHUB_MACOS_TOKEN 一致") {
                HStack(spacing: 8) {
                    if model.revealToken {
                        TextField("Bearer Token", text: $model.draft.authToken).liveHubField()
                    } else {
                        SecureField("Bearer Token", text: $model.draft.authToken).liveHubField()
                    }
                    Button { model.revealToken.toggle() } label: {
                        Image(systemName: model.revealToken ? "eye.slash" : "eye")
                    }
                    .buttonStyle(.borderless)
                    .help(model.revealToken ? "隐藏令牌" : "显示令牌")
                }
                .frame(width: 300)
            }
        }
    }

    private var storageCard: some View {
        card(title: "下载与存储", systemImage: "externaldrive.badge.plus") {
            fieldRow("保存目录", hint: "save_to_photos=false 时写入此目录") {
                HStack(spacing: 8) {
                    TextField("~/Library/Application Support/LiveHub/downloads", text: $model.draft.saveDirectory)
                        .liveHubField()
                    Button("选择…") { chooseDirectory() }
                        .modifier(LiveHubGlassButtonModifier())
                }
                .frame(width: 360)
            }
            fieldRow("最大并发", hint: "FIFO 队列同时执行的任务数") {
                Stepper(value: $model.draft.maxConcurrentTasks, in: 1...16) {
                    Text(verbatim: "\(model.draft.maxConcurrentTasks) 个")
                        .monospacedDigit()
                        .frame(width: 72, alignment: .trailing)
                }
                .frame(width: 160)
            }
            fieldRow("下载超时", hint: "单文件请求超时（秒）") {
                HStack(spacing: 6) {
                    TextField("120", value: $model.draft.downloadTimeout, format: .number)
                        .liveHubField()
                        .frame(width: 90)
                    Text("秒").foregroundStyle(.secondary)
                }
            }
            fieldRow("单文件上限", hint: "超过此大小的下载会被拒绝并清理") {
                Stepper(value: $model.draft.maxDownloadMB, in: 16...8192, step: 16) {
                    Text(verbatim: "\(model.draft.maxDownloadMB) MB")
                        .monospacedDigit()
                        .frame(width: 90, alignment: .trailing)
                }
                .frame(width: 180)
            }
        }
    }

    private var logPanel: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 8) {
                Label("服务日志", systemImage: "list.bullet.rectangle")
                    .font(.headline)
                Spacer()
                Text(verbatim: "\(logStore.entries.count)")
                    .font(.caption.monospacedDigit())
                    .foregroundStyle(.secondary)
                Button { logStore.clear() } label: {
                    Image(systemName: "trash")
                }
                .buttonStyle(.borderless)
                .help("清空日志")
            }
            Divider()
            if logStore.entries.isEmpty {
                VStack(spacing: 8) {
                    Image(systemName: "text.alignleft")
                        .font(.title3)
                        .foregroundStyle(.secondary)
                    Text("暂无日志")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                ScrollViewReader { proxy in
                    ScrollView(.vertical, showsIndicators: false) {
                        LazyVStack(alignment: .leading, spacing: 6) {
                            ForEach(logStore.entries) { entry in
                                logRow(entry).id(entry.id)
                            }
                        }
                        .padding(.vertical, 2)
                    }
                    .scrollIndicators(.never)
                    .onReceive(logStore.$entries) { entries in
                        guard let last = entries.last else { return }
                        withAnimation(.easeOut(duration: 0.15)) {
                            proxy.scrollTo(last.id, anchor: .bottom)
                        }
                    }
                }
            }
        }
        .padding(12)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .liveHubGlass(in: RoundedRectangle(cornerRadius: 22, style: .continuous))
    }

    private func logRow(_ entry: AppLogEntry) -> some View {
        HStack(alignment: .top, spacing: 6) {
            Circle()
                .fill(logColor(entry.level))
                .frame(width: 6, height: 6)
                .padding(.top, 4)
            VStack(alignment: .leading, spacing: 1) {
                Text(verbatim: entry.message)
                    .font(.system(.caption, design: .monospaced))
                    .foregroundStyle(.primary)
                    .textSelection(.enabled)
                    .fixedSize(horizontal: false, vertical: true)
                Text(entry.date.formatted(date: .omitted, time: .standard))
                    .font(.caption2.monospacedDigit())
                    .foregroundStyle(.tertiary)
            }
            Spacer(minLength: 0)
        }
    }

    private func logColor(_ level: String) -> Color {
        switch level {
        case "error": return .red
        case "warn": return .orange
        default: return .accentColor
        }
    }

    private var footer: some View {
        HStack(spacing: 12) {
            Text("保存后自动重启内置服务；配置写入 config.json，不修改 .env。")
                .font(.caption)
                .foregroundStyle(.secondary)
            Spacer()
            Button("恢复当前配置") { model.loadDraft() }
                .modifier(LiveHubGlassButtonModifier())
                .disabled(model.isSaving)
            Button {
                model.apply(service: service)
            } label: {
                if model.isSaving {
                    ProgressView().controlSize(.small)
                } else {
                    Label("保存并应用", systemImage: "checkmark.circle.fill")
                }
            }
            .modifier(LiveHubProminentButtonModifier())
            .disabled(model.isSaving)
        }
        .padding(.top, 2)
    }

    private var statusColor: Color {
        switch service.state {
        case .running: return .green
        case .starting, .stopping: return .orange
        case .failed: return .red
        case .stopped: return .gray
        }
    }

    private func card<Content: View>(
        title: String,
        systemImage: String,
        @ViewBuilder content: () -> Content
    ) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            Label(title, systemImage: systemImage)
                .font(.headline)
                .foregroundStyle(.primary)
            content()
        }
        .padding(14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .liveHubGlass(in: RoundedRectangle(cornerRadius: 22, style: .continuous))
    }

    private func fieldRow<Content: View>(
        _ title: String,
        hint: String? = nil,
        @ViewBuilder field: () -> Content
    ) -> some View {
        HStack(alignment: .center, spacing: 14) {
            VStack(alignment: .leading, spacing: 1) {
                Text(title).font(.callout.weight(.medium))
                if let hint {
                    Text(hint).font(.caption).foregroundStyle(.secondary)
                }
            }
            Spacer(minLength: 10)
            field()
        }
    }

    private func notice(_ message: String, systemImage: String, color: Color) -> some View {
        Label(message, systemImage: systemImage)
            .font(.callout)
            .foregroundStyle(color)
            .padding(.horizontal, 14)
            .padding(.vertical, 10)
            .frame(maxWidth: .infinity, alignment: .leading)
            .liveHubGlass(in: RoundedRectangle(cornerRadius: 14, style: .continuous))
    }

    private func chooseDirectory() {
        let panel = NSOpenPanel()
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.allowsMultipleSelection = false
        panel.canCreateDirectories = true
        panel.prompt = "选择"
        if panel.runModal() == .OK, let url = panel.url {
            model.draft.saveDirectory = url.path
        }
    }

    private func openSaveDirectory() {
        let path = (model.draft.saveDirectory as NSString).expandingTildeInPath
        try? FileManager.default.createDirectory(atPath: path, withIntermediateDirectories: true)
        NSWorkspace.shared.open(URL(fileURLWithPath: path, isDirectory: true))
    }

    private func openLogDirectory() {
        let url = FileManager.default.homeDirectoryForCurrentUser
            .appendingPathComponent("Library/Logs/LiveHub", isDirectory: true)
        try? FileManager.default.createDirectory(at: url, withIntermediateDirectories: true)
        NSWorkspace.shared.open(url)
    }
}

private extension View {
    @ViewBuilder
    func liveHubGlass<S: Shape>(in shape: S) -> some View {
        if #available(macOS 26.0, *) {
            self.glassEffect(.regular, in: shape)
        } else {
            self
                .background(.ultraThinMaterial, in: shape)
                .overlay(shape.stroke(.white.opacity(0.16), lineWidth: 1))
        }
    }

    func liveHubField() -> some View {
        self
            .textFieldStyle(.plain)
            .padding(.horizontal, 12)
            .padding(.vertical, 8)
            .background(Color.primary.opacity(0.06), in: RoundedRectangle(cornerRadius: 10, style: .continuous))
            .overlay(
                RoundedRectangle(cornerRadius: 10, style: .continuous)
                    .strokeBorder(Color.primary.opacity(0.12), lineWidth: 1)
            )
    }
}

private struct LiveHubProminentButtonModifier: ViewModifier {
    @ViewBuilder
    func body(content: Content) -> some View {
        if #available(macOS 26.0, *) {
            content.buttonStyle(.glassProminent)
        } else {
            content.buttonStyle(.borderedProminent)
        }
    }
}

private struct LiveHubGlassButtonModifier: ViewModifier {
    @ViewBuilder
    func body(content: Content) -> some View {
        if #available(macOS 26.0, *) {
            content.buttonStyle(.glass)
        } else {
            content.buttonStyle(.bordered)
        }
    }
}
