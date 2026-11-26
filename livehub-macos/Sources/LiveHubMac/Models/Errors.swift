import Foundation

/// Errors surfaced through the API and the launchd logs.
enum LiveHubError: LocalizedError, Sendable {
    case configuration(String)
    case invalidTask(String)
    case downloadFailed(String)
    case httpStatus(Int, String)
    case emptyFile(String)
    case imageProcessing(String)
    case videoProcessing(String)
    case photoLibraryDenied
    case photoLibraryFailure(String)
    case taskFailed(String)

    var errorDescription: String? {
        switch self {
        case .configuration(let message):
            return "配置错误: \(message)"
        case .invalidTask(let message):
            return "任务参数错误: \(message)"
        case .downloadFailed(let message):
            return "下载失败: \(message)"
        case .httpStatus(let status, let detail):
            return "下载失败: HTTP \(status) \(detail)"
        case .emptyFile(let name):
            return "下载失败: 文件为空 \(name)"
        case .imageProcessing(let message):
            return "图片处理失败: \(message)"
        case .videoProcessing(let message):
            return "视频处理失败: \(message)"
        case .photoLibraryDenied:
            return "未获得「照片」访问权限，请在 系统设置 -> 隐私与安全性 -> 照片 中授权"
        case .photoLibraryFailure(let message):
            return "照片库操作失败: \(message)"
        case .taskFailed(let message):
            return "任务处理失败: \(message)"
        }
    }
}
