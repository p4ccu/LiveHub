import Foundation

/// Serializes tasks per slot so multiple large downloads cannot exhaust the
/// network or hammer PhotoKit, while still allowing parallel processing.
actor TaskQueue {
    private let processor: TaskProcessor
    private let registry: TaskRegistry
    private var tails: [Task<Void, Never>?]

    init(processor: TaskProcessor, registry: TaskRegistry, maxConcurrency: Int) {
        self.processor = processor
        self.registry = registry
        self.tails = Array(repeating: nil, count: max(1, maxConcurrency))
    }

    func submit(_ task: ValidatedTask) {
        let slot = Self.slot(for: task.taskID, modulo: tails.count)
        let previous = tails[slot]

        // Assign the tail synchronously so concurrent submissions stay ordered
        // per slot. The detached task registers its queued state immediately and
        // then waits for the previous task in this slot.
        tails[slot] = Task.detached(priority: .utility) {
            [processor = self.processor, registry = self.registry] in
            await registry.markQueued(task.taskID)
            if let previous {
                _ = await previous.value
            }
            await registry.markRunning(task.taskID)
            do {
                try await processor.process(task)
                await registry.markSucceeded(task.taskID)
            } catch {
                await registry.markFailed(task.taskID, message: error.localizedDescription)
            }
        }
    }

    /// Waits for all currently queued work (useful for graceful shutdown/tests).
    func waitUntilIdle() async {
        for tail in tails {
            await tail?.value
        }
    }

    private static func slot(for taskID: String, modulo: Int) -> Int {
        var hash: UInt64 = 1_469_598_103_934_665_603
        for byte in taskID.utf8 {
            hash ^= UInt64(byte)
            hash = hash &* 1_099_511_628_211
        }
        return Int(hash % UInt64(modulo))
    }
}
