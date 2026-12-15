import CapsuleDraftCore
import SwiftUI

@main
struct CapsuleApp: App {
    var body: some Scene {
        Window("Capsule", id: "drafts") {
            DraftWindow()
                .frame(minWidth: 740, minHeight: 520)
        }
        .defaultSize(width: 940, height: 640)
    }
}

enum DraftCommand {
    case openExample, dismiss

    var shortcut: KeyboardShortcut {
        switch self {
        case .openExample: KeyboardShortcut("o", modifiers: .command)
        case .dismiss: .cancelAction
        }
    }

    func perform(on browser: inout DraftBrowser) {
        switch self {
        case .openExample: browser.openExample()
        case .dismiss: browser.dismiss()
        }
    }
}

private struct DraftWindow: View {
    @State private var browser = DraftBrowser()

    var body: some View {
        NavigationSplitView {
            List {
                Section("Public examples") {
                    Button {
                        DraftCommand.openExample.perform(on: &browser)
                    } label: {
                        Label("Hello", systemImage: "doc.text")
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .contentShape(Rectangle())
                    }
                    .keyboardShortcut(DraftCommand.openExample.shortcut)
                    .help("Open the bundled Hello draft (⌘O)")
                }
            }
            .navigationTitle("Tasks")
            .navigationSplitViewColumnWidth(min: 180, ideal: 210)
        } detail: {
            VStack(spacing: 0) {
                if browser.state != .empty {
                    HStack {
                        Text("Unregistered draft").font(.headline)
                        Spacer()
                        Button("Dismiss") { DraftCommand.dismiss.perform(on: &browser) }
                            .keyboardShortcut(DraftCommand.dismiss.shortcut)
                    }
                    .padding()
                    Divider()
                }
                detail.frame(maxWidth: .infinity, maxHeight: .infinity)
                Divider()
                Label("Approve and Run are unavailable. This offline viewer has no registration, approval service or execution backend.",
                      systemImage: "lock")
                    .foregroundStyle(.secondary)
                    .fixedSize(horizontal: false, vertical: true)
                    .padding()
            }
        }
    }

    @ViewBuilder private var detail: some View {
        switch browser.state {
        case .empty:
            ContentUnavailableView("No draft selected", systemImage: "doc",
                                   description: Text("Choose Hello in Tasks or press ⌘O."))
        case .valid(let draft):
            DraftDetail(draft: draft)
        case .invalid(let refusal):
            ContentUnavailableView("Invalid example", systemImage: "exclamationmark.triangle",
                                   description: Text(refusal.message))
        case .unavailable:
            ContentUnavailableView("Example unavailable", systemImage: "doc.questionmark",
                                   description: Text("The bundled source or input is missing."))
        }
    }
}

private extension DraftRefusal {
    var message: String {
        switch self {
        case .sourceBytes: "Source exceeds 262,144 bytes."
        case .sourceBOM: "Source starts with a byte order mark."
        case .sourceUTF8: "Source is not valid UTF-8."
        case .unexpectedSource: "Source differs from the public Hello example."
        case .unexpectedInput: "Input differs from the public Hello example."
        }
    }
}

private struct DraftDetail: View {
    let draft: DraftProjection

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                Text("Hello").font(.largeTitle.bold())
                Text("Public example · \(draft.runtimeProfile) requested")
                    .foregroundStyle(.secondary)
                GroupBox("main.mjs · Escaped UTF-8 bytes") {
                    VStack(alignment: .leading, spacing: 12) {
                        Text(verbatim: draft.escapedSource).monospaced()
                        commitment(draft.source)
                    }
                    .padding(8)
                }
                GroupBox("Input commitment · \(draft.inputSlot)") {
                    commitment(draft.input).padding(8)
                }
                GroupBox("Requested capabilities and limits") {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("Read inline JSON and return inline JSON only.")
                        LabeledContent("Output slot", value: draft.outputSlot)
                        LabeledContent("Maximum output", value: "\(draft.outputMaxJsonBytes) bytes")
                        LabeledContent("Wall time", value: "\(draft.wallTimeMs) ms")
                    }
                    .padding(8)
                }
            }
            .textSelection(.enabled)
            .padding(24)
        }
    }

    private func commitment(_ value: Commitment) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text("\(value.byteLength) bytes · SHA-256").foregroundStyle(.secondary)
            Text(verbatim: value.sha256).font(.callout.monospaced())
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .fixedSize(horizontal: false, vertical: true)
    }
}
