import CapsuleDraftCore
import Foundation

struct ReviewPresentation: Identifiable {
    let id: Int
    let title: String
    let sidebar: String
    let status: String
    let source: String
    let input: String
    let limits: String
    let result = "None. Never registered or run."
    let availability = "Approval and running are not available yet."
    let canReview: Bool

    init(_ draft: LocalDraft, locale: Locale, timeZone: TimeZone) {
        let projection = draft.projection
        let time = DateFormatter()
        time.locale = locale
        time.timeZone = timeZone
        time.timeStyle = .short
        let state = draft.state == .open ? "Open" : draft.state.rawValue

        id = draft.id
        title = "Hello #\(draft.id)"
        sidebar = "\(title) · \(state)"
        status = switch draft.state {
        case .open, .dismissed:
            "\(projection.status) · \(state) · expires \(time.string(from: draft.deadline))"
        case .expired:
            "\(projection.status) · Expired at \(time.string(from: draft.deadline))"
        case .cancelled, .declined:
            "\(projection.status) · \(state)"
        }
        source = "\(projection.source.entrypoint) · \(projection.source.byteLength) bytes · SHA-256 \(projection.source.sha256.prefix(12))"
        input = "inline JSON · \(projection.input.byteLength) bytes"
        limits = "\(projection.limits.wallTimeMs) ms wall time · \(projection.limits.outputMaxBytes) bytes output"
        canReview = draft.state == .open
    }
}
