import Foundation

/// FIFO queue with a strict upper bound on concurrently executing tasks.
/// It replaces the previous per-taskID hash-slot scheme, which could serialize
/// unrelated tasks that happened to collide in the same slot.
actor TaskQueue {
    private let processor: any TaskProcessing
    private let registry: TaskRegistry
    private let maxConcurrency: Int
    private var pending: [ValidatedTask] = []
    private var runningCount = 0
    private var waiters: [UUID: CheckedContinuation<Void, Never>] = [:]

    init(processor: any TaskProcessing, registry: TaskRegistry, maxConcurrency: Int) {
        self.processor = processor
        self.registry = registry
        self.maxConcurrency = max(1, maxConcurrency)
    }

    func submit(_ task: ValidatedTask) async {
        await registry.markQueued(task.taskID)
        pending.append(task)
        AppLog.info("任务排队：\(task.taskID) platform=\(task.platform) author=\(task.author)")
        drain()
    }

    private func drain() {
        while runningCount < maxConcurrency, !pending.isEmpty {
            let task = pending.removeFirst()
            runningCount += 1
            let processor = self.processor
            let registry = self.registry
            Task.detached(priority: .utility) { [weak self] in
                await registry.markRunning(task.taskID)
                AppLog.info("任务开始：\(task.taskID)")
                do {
                    try await processor.process(task)
                    await registry.markSucceeded(task.taskID)
                    AppLog.info("任务成功：\(task.taskID)")
                } catch {
                    await registry.markFailed(task.taskID, message: error.localizedDescription)
                    AppLog.error("任务失败：\(task.taskID)：\(error.localizedDescription)")
                }
                await self?.workerFinished()
            }
        }
    }

    private func workerFinished() {
        runningCount = max(0, runningCount - 1)
        drain()
        resumeWaitersIfIdle()
    }

    private func resumeWaitersIfIdle() {
        guard pending.isEmpty, runningCount == 0 else {
            return
        }
        let continuations = Array(waiters.values)
        waiters.removeAll()
        for continuation in continuations {
            continuation.resume()
        }
    }

    /// Waits for all queued and running work to finish.
    func waitUntilIdle() async {
        if pending.isEmpty, runningCount == 0 {
            return
        }
        await withCheckedContinuation { (continuation: CheckedContinuation<Void, Never>) in
            waiters[UUID()] = continuation
        }
    }

    /// Waits for idle work, resuming after timeout so shutdown cannot hang forever.
    func waitUntilIdle(timeout: TimeInterval) async {
        if pending.isEmpty, runningCount == 0 {
            return
        }
        let waiterID = UUID()
        let timeoutTask = Task { [weak self] in
            try? await Task.sleep(nanoseconds: UInt64(max(0, timeout) * 1_000_000_000))
            await self?.resumeWaiter(waiterID)
        }
        await withCheckedContinuation { (continuation: CheckedContinuation<Void, Never>) in
            waiters[waiterID] = continuation
        }
        timeoutTask.cancel()
    }

    private func resumeWaiter(_ id: UUID) {
        if let continuation = waiters.removeValue(forKey: id) {
            continuation.resume()
        }
    }
}
