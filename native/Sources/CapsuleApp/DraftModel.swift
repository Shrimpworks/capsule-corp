import CapsuleDraftCore
import Foundation
import Observation

@MainActor @Observable
final class DraftModel {
    private(set) var browser: DraftBrowser
    @ObservationIgnored private var wakeup: Timer?
    @ObservationIgnored private var visible = false

    init(browser: DraftBrowser = DraftBrowser()) {
        self.browser = browser
    }

    // Keep owner content separate from the public Hello example and its history.
    private(set) var pendingDraft: DraftResult?

    func openDraftBytes(_ bytes: Data) {
        pendingDraft = projectDraft(bytes)
    }

    static func initial(arguments: [String] = Array(CommandLine.arguments.dropFirst()),
                        input: FileHandle = .standardInput) -> DraftModel {
        let model = DraftModel()
        if arguments == ["--draft-stdin"], let bytes = try? readProposalBytes(input) {
            model.openDraftBytes(bytes)
        }
        return model
    }

    func perform(_ command: DraftCommand) {
        command.perform(on: &browser)
        refresh()
    }

    func create() {
        browser.createLocalDraft()
        refresh()
    }

    func select(_ id: Int) {
        browser.revisit(id)
        scheduleExpiry()
    }

    func review(_ id: Int, action: LocalDraft.Action) {
        guard browser.selected?.id == id else { return }
        browser.apply(action)
        refresh()
    }

    func setVisible(_ visible: Bool) {
        self.visible = visible
        refresh()
    }

    func refresh() {
        browser.refresh()
        scheduleExpiry()
    }

    // One wake-up for the earliest open review. The core checks the actual
    // deadline again on every action, including after system sleep.
    private func scheduleExpiry() {
        wakeup?.invalidate()
        wakeup = nil
        guard visible, let deadline = browser.history.lazy.filter({ $0.state == .open })
            .map(\.deadline).min() else { return }
        let timer = Timer(fire: deadline, interval: 0, repeats: false) { [weak self] _ in
            MainActor.assumeIsolated { self?.refresh() }
        }
        wakeup = timer
        RunLoop.main.add(timer, forMode: .common)
    }
}
