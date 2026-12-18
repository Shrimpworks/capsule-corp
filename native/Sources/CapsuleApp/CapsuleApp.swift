import CapsuleDraftCore
import SwiftUI

@main
struct CapsuleApp: App {
    @State private var model = DraftModel.initial()
    @State private var sidebar = SidebarState()

    var body: some Scene {
        Window("Capsule", id: "drafts") {
            DraftWindow(model: model, sidebar: sidebar)
                .frame(minWidth: 740, minHeight: 520)
        }
        .commands { SidebarCommands(sidebar: sidebar) }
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
        case .dismiss: browser.closePreview()
        }
    }
}

struct DraftWindow: View {
    let model: DraftModel
    @Bindable var sidebar: SidebarState

    private enum Row: Hashable {
        case hello
        case draft(Int)
    }

    private var selection: Binding<Row?> {
        Binding {
            if let draft = model.browser.selected { return .draft(draft.id) }
            return model.browser.state == .empty ? nil : .hello
        } set: { row in
            switch row {
            case .hello: model.perform(.openExample)
            case .draft(let id): model.select(id)
            case nil: break
            }
        }
    }

    @Environment(\.locale) private var locale
    @Environment(\.timeZone) private var timeZone
    @Environment(\.scenePhase) private var phase

    private func presentation(_ draft: LocalDraft) -> ReviewPresentation {
        ReviewPresentation(draft, locale: locale, timeZone: timeZone)
    }

    var body: some View {
        NavigationSplitView(columnVisibility: $sidebar.columnVisibility) {
            List(selection: selection) {
                Section("Public examples") {
                    Text("Hello")
                        .tag(Row.hello)
                        .accessibilityLabel("Hello, public example")
                }
                Section("This session") {
                    ForEach(model.browser.history) { draft in
                        let row = presentation(draft)
                        Text(row.sidebar)
                            .tag(Row.draft(row.id))
                            .accessibilityLabel(row.sidebar)
                    }
                }
            }
            .background(SidebarCollapseBehavior())
            .navigationTitle("Tasks")
            .navigationSplitViewColumnWidth(min: 180, ideal: 210)
        } detail: {
            if let selected = model.browser.selected {
                ReviewDetail(review: presentation(selected), model: model)
            } else {
                // A zero-width sizing pass wraps the footer one character per line,
                // forcing the split view taller than the window and clipping the list.
                preview.frame(minWidth: 400)
            }
        }
        .background {
            // Keep Cmd-O available independently of sidebar focus and visibility.
            Button { model.perform(.openExample) } label: { EmptyView() }
                .keyboardShortcut(DraftCommand.openExample.shortcut)
                .buttonStyle(.plain)
                .focusable(false)
                .allowsHitTesting(false)
                .accessibilityHidden(true)
        }
        .onExitCommand { model.perform(.dismiss) }
        .onAppear { model.setVisible(true) }
        .onDisappear { model.setVisible(false) }
        .onChange(of: phase) { _, phase in
            if phase == .active { model.refresh() }
        }
    }

    private var preview: some View {
        VStack(spacing: 0) {
            if model.browser.state != .empty {
                HStack {
                    Text("Unregistered draft").font(.headline)
                    Spacer()
                    if case .valid = model.browser.state {
                        Button("Create local draft") { model.create() }
                            .accessibilityLabel("Create local draft from Hello")
                    }
                    Button("Dismiss") { model.perform(.dismiss) }
                        .keyboardShortcut(DraftCommand.dismiss.shortcut)
                }
                .padding()
                Divider()
            }
            detail.frame(maxWidth: .infinity, maxHeight: .infinity)
            Divider()
            Label(DraftProjection.localReason, systemImage: "lock")
                .foregroundStyle(.secondary)
                .fixedSize(horizontal: false, vertical: true)
                .padding()
        }
    }

    @ViewBuilder private var detail: some View {
        switch model.browser.state {
        case .empty:
            ContentUnavailableView("No draft selected", systemImage: "doc",
                                   description: Text("Choose Hello in Tasks or press ⌘O."))
        case .valid(let draft):
            DraftDetail(draft: draft)
        case .invalid(let refusal):
            ContentUnavailableView("Invalid example", systemImage: "exclamationmark.triangle",
                                   description: Text("Proposal refused · \(refusal.classification) · \(refusal.code)"))
        case .unavailable:
            ContentUnavailableView("Example unavailable", systemImage: "doc.questionmark",
                                   description: Text("The bundled source or input is missing."))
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
                        Text(verbatim: draft.source.display).monospaced()
                        commitment(draft.source.byteLength, draft.source.sha256)
                    }
                    .padding(8)
                }
                GroupBox("Input commitment · \(draft.requestedCapabilities.inlineJsonInput)") {
                    commitment(draft.input.byteLength, draft.input.sha256).padding(8)
                }
                GroupBox("Requested capabilities and limits") {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("Read inline JSON and return inline JSON only.")
                        LabeledContent("Output slot", value: draft.requestedCapabilities.inlineJsonOutput)
                        LabeledContent("Maximum output", value: "\(draft.limits.outputMaxBytes) bytes")
                        LabeledContent("Wall time (\(draft.limits.wallTimeOrigin))", value: "\(draft.limits.wallTimeMs) ms")
                    }
                    .padding(8)
                }
            }
            .textSelection(.enabled)
            .padding(24)
        }
    }

    private func commitment(_ byteLength: Int, _ digest: String) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text("\(byteLength) bytes · SHA-256").foregroundStyle(.secondary)
            Text(verbatim: digest).font(.callout.monospaced())
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .fixedSize(horizontal: false, vertical: true)
    }
}
