import Foundation
import Testing
@testable import LiveHubMac

private actor ProbeProcessor: TaskProcessing {
    private var active = 0
    private var maxActive = 0
    private var started: [String] = []
    private let delayNanoseconds: UInt64

    init(delayNanoseconds: UInt64) {
        self.delayNanoseconds = delayNanoseconds
    }

    func process(_ task: ValidatedTask) async throws {
        active += 1
        maxActive = max(maxActive, active)
        started.append(task.taskID)
        try? await Task.sleep(nanoseconds: delayNanoseconds)
        active -= 1
    }

    func stats() -> (maxActive: Int, started: [String]) {
        (maxActive, started)
    }
}

@Suite("TaskQueue")
struct TaskQueueTests {
    private func makeTask(_ taskID: String) -> ValidatedTask {
        ValidatedTask(
            taskID: taskID,
            platform: "xiaohongshu",
            title: "标题",
            author: "作者",
            albumName: "LiveHub",
            saveToPhotos: false,
            headers: [:],
            items: [
                ValidatedMediaItem(
                    type: .image,
                    imageURL: URL(string: "https://img.example/1.jpg"),
                    videoURL: nil
                )
            ]
        )
    }

    @Test func submitRegistersQueuedStateBeforeReturning() async throws {
        let processor = ProbeProcessor(delayNanoseconds: 50_000_000)
        let registry = TaskRegistry()
        let queue = TaskQueue(processor: processor, registry: registry, maxConcurrency: 2)

        await queue.submit(makeTask("queued-task"))
        let snapshot = await registry.snapshot(for: "queued-task")
        #expect(snapshot != nil)
        if let snapshot {
            #expect(
                [TaskSnapshot.State.queued, .running, .succeeded].contains(snapshot.state)
            )
        }
        await queue.waitUntilIdle(timeout: 2)
    }

    @Test func fifoConcurrencyLimitAndCompletion() async throws {
        let processor = ProbeProcessor(delayNanoseconds: 60_000_000)
        let registry = TaskRegistry()
        let queue = TaskQueue(processor: processor, registry: registry, maxConcurrency: 2)

        for index in 0..<6 {
            await queue.submit(makeTask("task-\(index)"))
        }
        await queue.waitUntilIdle(timeout: 5)

        let stats = await processor.stats()
        #expect(stats.maxActive == 2)
        #expect(stats.started.count == 6)
        #expect(Set(stats.started).count == 6)
        #expect(Array(stats.started.prefix(2)) == ["task-0", "task-1"])

        for index in 0..<6 {
            let snapshot = await registry.snapshot(for: "task-\(index)")
            #expect(snapshot?.state == .succeeded)
        }
    }

    @Test func registryPrunesOldestAboveHardLimit() async {
        let registry = TaskRegistry()
        for index in 0..<505 {
            await registry.markQueued("task-\(index)")
        }
        let count = await registry.count()
        #expect(count == 500)
        let oldest = await registry.snapshot(for: "task-0")
        let newest = await registry.snapshot(for: "task-504")
        #expect(oldest == nil)
        #expect(newest != nil)
    }
}
