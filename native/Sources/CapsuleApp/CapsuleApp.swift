import CapsuleDraftCore
import SwiftUI

@main
struct CapsuleApp: App {
    @State private var browser = DraftBrowser()

    var body: some Scene {
        Window("Capsule", id: "drafts") {
            DraftWindow(browser: $browser)
                .frame(minWidth: 740, minHeight: 520)
        }
        .defaultSize(width: 940, height: 640)
    }
}

enum DraftCommand {
    case openExample, create, cancel, decline, dismiss

    var shortcut: KeyboardShortcut {
        switch self {
        case .openExample: KeyboardShortcut("o", modifiers: .command)
        case .create: KeyboardShortcut("n", modifiers: [.command, .shift])
        case .cancel: KeyboardShortcut("k", modifiers: [.command, .shift])
        case .decline: KeyboardShortcut("d", modifiers: [.command, .shift])
        case .dismiss: .cancelAction
        }
    }

    func perform(on browser: inout DraftBrowser) {
        switch self {
        case .openExample: browser.openExample()
        case .create: browser.createLocalDraft()
        case .cancel: browser.apply(.cancel)
        case .decline: browser.apply(.decline)
        case .dismiss: browser.dismiss()
        }
    }
}

private struct DraftWindow: View {
    @Binding var browser: DraftBrowser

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
                Section("Local drafts · This session") {
                    if browser.history.isEmpty {
                        Text("No local drafts").foregroundStyle(.secondary)
                    }
                    ForEach(browser.history.reversed()) { task in
                        Button {
                            browser.revisit(task.id)
                        } label: {
                            VStack(alignment: .leading) {
                                Text("Hello #\(task.id)")
                                Text(task.state.rawValue).foregroundStyle(.secondary)
                            }
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .contentShape(Rectangle())
                        }
                        .accessibilityLabel("Local draft Hello #\(task.id), \(task.state.rawValue)")
                        .accessibilityAddTraits(browser.selected?.id == task.id ? .isSelected : [])
                    }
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
                        Button(browser.selected?.state == .open ? "Dismiss draft" : "Close") {
                            DraftCommand.dismiss.perform(on: &browser)
                        }
                        .keyboardShortcut(DraftCommand.dismiss.shortcut)
                    }
                    .padding()
                    Divider()
                }
                detail.frame(maxWidth: .infinity, maxHeight: .infinity)
                Divider()
                VStack(alignment: .leading, spacing: 8) {
                    Text("Nothing approved or run.").font(.headline)
                    unavailable("Approve", reason: LocalDraft.approvalReason)
                    unavailable("Run", reason: LocalDraft.runReason)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding()
            }
        }
        .task(id: browser.history.contains { $0.state == .open }) {
            while browser.history.contains(where: { $0.state == .open }) {
                if browser.history.contains(where: { $0.state == .open && $0.deadline <= Date.now }) {
                    browser.refresh()
                }
                do { try await Task.sleep(for: .seconds(1)) }
                catch { return }
            }
        }
    }

    private func unavailable(_ title: String, reason: String) -> some View {
        HStack {
            Button(title) {}.disabled(true)
                .accessibilityLabel("\(title) unavailable. \(reason)")
            Text(reason).foregroundStyle(.secondary)
                .fixedSize(horizontal: false, vertical: true)
        }
    }

    @ViewBuilder private var detail: some View {
        switch browser.state {
        case .empty:
            ContentUnavailableView("No draft selected", systemImage: "doc",
                                   description: Text("Choose Hello in Tasks or press ⌘O."))
        case .valid(let draft):
            DraftDetail(draft: draft, browser: $browser, task: nil)
        case .local:
            if let task = browser.selected {
                DraftDetail(draft: task.projection, browser: $browser, task: task)
                    .id(task.id)
            }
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
    @Binding var browser: DraftBrowser
    let task: LocalDraft?
    @State private var inspecting = false

    @ViewBuilder private func review(_ task: LocalDraft) -> some View {
        Text("Local draft · Hello #\(task.id)").font(.title.bold())
        Text(task.state.rawValue).font(.headline)
            .accessibilityLabel("Review state: \(task.state.rawValue)")
        if let reason = task.declineReason { Text(reason) }
        if task.state == .open || task.state == .expired {
            LabeledContent(task.state == .open ? "Review expires" : "Review expired",
                           value: task.deadline.formatted(date: .abbreviated, time: .standard))
        }
        if task.state == .open {
            HStack {
                Button("Cancel draft") { DraftCommand.cancel.perform(on: &browser) }
                    .keyboardShortcut(DraftCommand.cancel.shortcut)
                Button("Decline draft") { DraftCommand.decline.perform(on: &browser) }
                    .keyboardShortcut(DraftCommand.decline.shortcut)
            }
        }
        DisclosureGroup("Result · Unavailable", isExpanded: $inspecting) {
            Label(LocalDraft.result, systemImage: "doc.questionmark")
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(8)
        }
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                if let task {
                    review(task)
                } else {
                    Text("Hello · Public example").font(.title.bold())
                    Button("Create local draft") { DraftCommand.create.perform(on: &browser) }
                        .keyboardShortcut(DraftCommand.create.shortcut)
                    Text("Review for 15 minutes. History clears when you quit.")
                }
                Text("Bundled Hello example · \(draft.runtimeProfile) requested")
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
