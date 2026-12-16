import Foundation

public struct DraftBrowser {
    public enum State: Equatable {
        case empty, valid(DraftProjection), invalid(DraftRefusal), unavailable
    }

    public private(set) var state: State = .empty
    package private(set) var history: [LocalDraft] = []
    // Keep the preview state independent of session-local review selection.
    private var selectedID: Int?
    private let now: () -> Date

    /// Start a new, empty session using the system clock for local expiry.
    public init() {
        self.init(now: Date.init)
    }

    package init(now: @escaping () -> Date) {
        self.now = now
    }

    package var selected: LocalDraft? {
        guard let id = selectedID else { return nil }
        return history[id - 1]
    }

    package mutating func createLocalDraft() {
        guard selectedID == nil, case .valid(let projection) = state else { return }
        let id = history.count + 1
        history.append(LocalDraft(id: id, projection: projection, now: now()))
        selectedID = id
    }

    package mutating func revisit(_ id: Int) {
        guard id > 0, id <= history.count else { return }
        refresh()
        selectedID = id
        state = .valid(history[id - 1].projection)
    }

    package mutating func refresh() {
        let instant = now()
        for index in history.indices where history[index].state == .open {
            history[index].apply(.expire, at: instant)
        }
    }

    @discardableResult
    package mutating func apply(_ action: LocalDraft.Action) -> Bool {
        guard let id = selectedID else { return false }
        return history[id - 1].apply(action, at: now())
    }

    // Exact examples/jobs/hello.proposal.json, embedded to avoid runtime file access.
    static let hello = Data(#"""
    {
      "apiVersion": "capsule.dev/v0",
      "kind": "JobProposal",
      "source": {
        "entrypoint": "main.mjs",
        "files": {
          "main.mjs": "export default function (input) { return input; }\n"
        }
      },
      "runtimeProfile": "bun-data@1",
      "input": {
        "slot": "primary-data",
        "kind": "inline-json",
        "value": {
          "message": "hello"
        }
      },
      "requestedLimits": {
        "wallTimeMs": 5000
      },
      "outputs": [
        {
          "slot": "transformed-json",
          "kind": "inline-json",
          "maxBytes": 65536
        }
      ],
      "labels": {
        "example": "hello"
      }
    }

    """#.utf8)

    public mutating func openExample() {
        open(Self.hello)
    }

    mutating func open(_ proposal: Data?) {
        selectedID = nil
        guard let proposal else {
            state = .unavailable
            return
        }
        switch projectDraft(proposal) {
        case .draft(let draft): state = .valid(draft)
        case .refusal(let reason): state = .invalid(reason)
        }
    }

    /// End an open local review and clear the preview, retaining session history.
    public mutating func dismiss() {
        apply(.dismiss)
        closePreview()
    }

    /// Close the preview without ending the selected review.
    package mutating func closePreview() {
        selectedID = nil
        state = .empty
    }
}
