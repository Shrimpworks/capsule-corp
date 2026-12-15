import Foundation

public struct DraftBrowser {
    public enum State: Equatable {
        case empty, valid(DraftProjection), invalid(DraftRefusal), unavailable
    }

    public private(set) var state: State = .empty
    public init() {}

    public mutating func openExample() {
        // Embedded bytes from examples/jobs/hello.proposal.json. No path or URL input.
        open(source: Data("export default function (input) { return input; }\n".utf8),
             input: Data(#"{"message":"hello"}"#.utf8))
    }

    mutating func open(source: Data?, input: Data?) {
        guard let source, let input else {
            state = .unavailable
            return
        }
        do {
            state = .valid(try DraftProjection.hello(source: source, input: input))
        } catch {
            state = .invalid(error)
        }
    }

    public mutating func dismiss() {
        state = .empty
    }
}
