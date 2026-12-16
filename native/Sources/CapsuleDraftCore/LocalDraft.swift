import Foundation

/// IDs are one-based positions in this session's append-only list.
package struct LocalDraft: Identifiable, Equatable {
    package enum State: String, CaseIterable {
        case open = "Under review"
        case cancelled = "Cancelled"
        case declined = "Declined"
        case expired = "Expired"
        case dismissed = "Dismissed"
    }

    package enum Action: CaseIterable {
        case cancel, decline, dismiss, expire
    }

    package let id: Int
    package let projection: DraftProjection
    package let deadline: Date
    package private(set) var state: State = .open

    package var declineReason: String? {
        state == .declined ? "Owner chose not to proceed." : nil
    }

    static let result = "No result: never registered or run"
    static let approvalReason = "Approval requires the trusted Broker display fetching Supervisor-registered bytes."
    static let runReason = "Execution BLOCKED. Local drafts cannot be registered or run."

    init(id: Int, projection: DraftProjection, now: Date) {
        self.id = id
        self.projection = projection
        deadline = now.addingTimeInterval(15 * 60)
    }

    /// Expiry takes precedence even if the UI has not refreshed since sleep.
    @discardableResult
    mutating func apply(_ action: Action, at now: Date) -> Bool {
        guard state == .open else { return false }
        if now >= deadline {
            state = .expired
            return action == .expire
        }
        switch action {
        case .cancel: state = .cancelled
        case .decline: state = .declined
        case .dismiss: state = .dismissed
        case .expire: return false
        }
        return true
    }
}
