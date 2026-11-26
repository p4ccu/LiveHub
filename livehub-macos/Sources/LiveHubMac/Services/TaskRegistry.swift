import Foundation

struct TaskSnapshot: Sendable {
    enum State: String, Sendable {
        case queued
        case running
        case succeeded
        case failed
    }

    let taskID: String
    let state: State
    let message: String
    let updatedAt: Date
}

/// In-memory task states exposed by GET /api/v1/tasks/:taskID.
actor TaskRegistry {
    private var snapshots: [String: TaskSnapshot] = [:]

    func markQueued(_ taskID: String) {
        store(taskID: taskID, state: .queued, message: "任务已排队")
    }

    func markRunning(_ taskID: String) {
        store(taskID: taskID, state: .running, message: "正在下载与合成")
    }

    func markSucceeded(_ taskID: String) {
        store(taskID: taskID, state: .succeeded, message: "任务已完成")
    }

    func markFailed(_ taskID: String, message: String) {
        store(taskID: taskID, state: .failed, message: message)
    }

    func snapshot(for taskID: String) -> TaskSnapshot? {
        snapshots[taskID]
    }

    private func store(taskID: String, state: TaskSnapshot.State, message: String) {
        snapshots[taskID] = TaskSnapshot(
            taskID: taskID,
            state: state,
            message: message,
            updatedAt: Date()
        )
        pruneIfNeeded()
    }

    private func pruneIfNeeded() {
        guard snapshots.count > 500 else {
            return
        }
        let cutoff = Date().addingTimeInterval(-24 * 60 * 60)
        snapshots = snapshots.filter { $0.value.updatedAt > cutoff }
    }
}
