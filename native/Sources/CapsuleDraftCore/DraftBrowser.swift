import Foundation

public struct DraftBrowser {
    public enum State: Equatable {
        case empty, valid(DraftProjection), invalid(DraftRefusal), unavailable
    }

    public private(set) var state: State = .empty
    public init() {}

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
        guard let proposal else {
            state = .unavailable
            return
        }
        switch projectDraft(proposal) {
        case .draft(let draft): state = .valid(draft)
        case .refusal(let reason): state = .invalid(reason)
        }
    }

    public mutating func dismiss() {
        state = .empty
    }
}
