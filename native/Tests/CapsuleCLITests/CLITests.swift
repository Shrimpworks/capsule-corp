@testable import CapsuleApp
@testable import CapsuleDraftCore
import Foundation
import Testing
@testable import capsule

private let native = URL(fileURLWithPath: #filePath)
    .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent()

private struct Output {
    let status: Int32
    let bytes: Data
    let error: Data
}

private func invoke(_ arguments: [String], input: Data = Data()) throws -> Output {
    let home = try temporaryDirectory()
    defer { try? FileManager.default.removeItem(at: home) }
    let process = Process()
    process.environment = ["HOME": home.path]
    process.executableURL = native.appending(path: ".build/debug/capsule")
    process.arguments = arguments
    let stdin = Pipe(), stdout = Pipe(), stderr = Pipe()
    process.standardInput = stdin
    process.standardOutput = stdout
    process.standardError = stderr
    try process.run()
    try stdin.fileHandleForWriting.write(contentsOf: input)
    try stdin.fileHandleForWriting.close()
    let bytes = stdout.fileHandleForReading.readDataToEndOfFile()
    let error = stderr.fileHandleForReading.readDataToEndOfFile()
    process.waitUntilExit()
    return Output(status: process.terminationStatus, bytes: bytes, error: error)
}

private func temporaryDirectory() throws -> URL {
    // Foundation can shorten /private/var back to the /var symlink on macOS.
    let root = try #require(realpath(FileManager.default.temporaryDirectory.path, nil))
    defer { free(root) }
    let directory = URL(fileURLWithPath: String(cString: root))
        .appending(path: UUID().uuidString)
    try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
    return directory
}

// Inject bytes through the existing browser seam. Only Hello is bundled in the app.
@MainActor
private func checkPresentation(_ bytes: Data, against result: DraftResult, id: String) throws {
    var browser = DraftBrowser(now: { Date(timeIntervalSince1970: 0) })
    browser.open(bytes)
    let model = DraftModel(browser: browser)
    switch result {
    case .refusal(let reason):
        #expect(model.browser.state == .invalid(reason), "Refusal: \(id)")
        model.create()
        #expect(model.browser.history.isEmpty, "Refused draft created: \(id)")
    case .draft(let draft):
        #expect(model.browser.state == .valid(draft), "Preview: \(id)")
        model.create()
        let selected = try #require(model.browser.selected, "Review: \(id)")
        #expect(selected.projection == draft, "Commitments: \(id)")
        let review = ReviewPresentation(selected, locale: Locale(identifier: "en_GB"),
                                        timeZone: try #require(TimeZone(secondsFromGMT: 0)))
        #expect(review.source == "\(draft.source.entrypoint) · \(draft.source.byteLength) bytes · SHA-256 \(draft.source.sha256.prefix(12))", "Source: \(id)")
        #expect(review.input == "inline JSON · \(draft.input.byteLength) bytes", "Input: \(id)")
        #expect(review.limits == "\(draft.limits.wallTimeMs) ms wall time · \(draft.limits.outputMaxBytes) bytes output", "Limits: \(id)")
    }
}

@MainActor
@Test func cliParity() throws {
    let directory = try temporaryDirectory()
    defer { try? FileManager.default.removeItem(at: directory) }
    let file = directory.appending(path: "private-name")
    let corpus = native.deletingLastPathComponent().appending(path: "schemas/conformance/draft-projection-v0/cases.json")
    let cases = try #require(JSONSerialization.jsonObject(with: Data(contentsOf: corpus)) as? [[String: Any]])
    #expect(cases.count == 22)
    for row in cases {
        let id = try #require(row["id"] as? String)
        let encoded = try #require(row["proposalBase64"] as? String)
        let proposal = try #require(Data(base64Encoded: encoded))
        try proposal.write(to: file)
        let expected = try #require(row["expected"] as? [String: Any])
        let status: Int32 = expected["kind"] as? String == "draft" ? 0 : 1
        let answer = try JSONSerialization.data(withJSONObject: expected, options: [.sortedKeys, .withoutEscapingSlashes])
        let core = projectDraft(proposal)
        let encoder = JSONEncoder()
        encoder.outputFormatting = [.sortedKeys, .withoutEscapingSlashes]
        #expect(try encoder.encode(core) == answer, "Core: \(id)")
        var received: Data?
        let (opened, _) = try CLI.run(["draft", "open", file.path]) { received = $0 }
        #expect(opened == status && received == proposal)
        let model = DraftModel()
        model.openDraftBytes(try #require(received))
        #expect(model.pendingDraft == core)
        #expect(model.browser.state == .empty && model.browser.history.isEmpty)
        try checkPresentation(proposal, against: core, id: id)
        for action in ["validate", "preview"] {
            let args = ["draft", action, "--json"]
            let (code, bytes) = try CLI.run(args + [file.path])
            #expect(code == status && bytes == answer, "File: \(action) \(id)")
            let result = try invoke(args, input: proposal)
            #expect(result.status == status && result.bytes == answer, "Pipe: \(action) \(id)")
            #expect(result.error.isEmpty)
        }
    }
}

@MainActor
@Test func rawBoundary() throws {
    let directory = try temporaryDirectory()
    defer { try? FileManager.default.removeItem(at: directory) }
    let file = directory.appending(path: "proposal")
    let args = ["draft", "validate", "--json"]
    var data = DraftBrowser.hello
    data.append(Data(repeating: 32, count: 2_097_152 - data.count))
    #expect(try invoke(args, input: data).status == 0)
    try data.write(to: file)
    #expect(try readProposalFile(file.path) == data)
    data.append(32)
    try data.write(to: file)
    let (code, _) = try CLI.run(["draft", "open", file.path]) { _ in Issue.record("Sent oversized file") }
    #expect(code == 1)
    let pipe = try invoke(args, input: data)
    let named = try invoke(args + [file.path])
    #expect(pipe.status == 1 && named.status == 1)
    #expect(pipe.bytes == named.bytes)
    let refusal = DraftRefusal.malformed("RAW_BYTES")
    #expect(try JSONDecoder().decode(DraftRefusal.self, from: pipe.bytes) == refusal)
    #expect(projectDraft(data) == .refusal(refusal))
    try checkPresentation(data, against: .refusal(refusal), id: "raw-over")
}

@Test func usageListsOnlyLocalCommands() throws {
    for arguments in [["--help"], ["draft", "--help"]] {
        let output = try invoke(arguments)
        #expect(output.status == 2 && output.bytes.isEmpty)
        #expect(output.error == Data("Usage: capsule draft (validate|preview) [--json] [file]\n       capsule draft open <file>\n".utf8))
    }
}

@Test func closedCommands() throws {
    var invalid = [[], ["draft", "open"], ["draft", "open", "--json", "one"],
                   ["draft", "open", "one", "two"], ["draft"], ["draft", "validate", "one", "two"],
                   ["draft", "preview", "--json", "--json"], ["draft", "preview", "--unknown"]]
    for name in ["register", "submit", "approve", "run", "launch", "sign"] {
        invalid += [[name], ["draft", name]]
    }
    for args in invalid {
        let output = try invoke(args)
        #expect(output.status == 2 && output.bytes.isEmpty && !output.error.isEmpty)
    }
}

@Test func rejectNonRegularAndLinkedPaths() throws {
    let directory = try temporaryDirectory()
    defer { try? FileManager.default.removeItem(at: directory) }
    let file = directory.appending(path: "proposal")
    try DraftBrowser.hello.write(to: file)
    let link = directory.appending(path: "link")
    try FileManager.default.createSymbolicLink(at: link, withDestinationURL: file)
    let parent = directory.appending(path: "parent")
    try FileManager.default.createSymbolicLink(at: parent, withDestinationURL: directory)
    let fifo = directory.appending(path: "fifo")
    try #require(mkfifo(fifo.path, 0o600) == 0)
    for url in [directory, link, parent.appending(path: "proposal"), fifo, directory.appending(path: "absent")] {
        let output = try invoke(["draft", "open", url.path])
        #expect(output.status == 2 && output.bytes.isEmpty)
        #expect(!String(decoding: output.error, as: UTF8.self).contains(directory.path))
    }
}

@Test func humanPreview() throws {
    let output = try invoke(["draft", "preview"], input: DraftBrowser.hello)
    let text = String(decoding: output.bytes, as: UTF8.self)
    #expect(text.contains("Unregistered draft"))
    #expect(text.contains(DraftProjection.localReason))
    #expect(text.contains("5000 ms") && text.contains("65536 bytes"))
    #expect(text.contains("Escaped source:"))
}

@Test func humanRefusal() throws {
    let output = try invoke(["draft", "validate"], input: Data("{".utf8))
    let expected = """
    Draft refused. Check that the proposal is valid UTF-8 JSON with unique keys.
    Registration, approval, signing and launch are unavailable for local drafts.

    """
    #expect(output.status == 1)
    #expect(output.bytes == Data(expected.utf8))
    #expect(output.error.isEmpty)
}

@Test func humanArrayLimitRefusal() throws {
    let proposal = String(decoding: DraftBrowser.hello, as: UTF8.self)
        .replacingOccurrences(of: #""message": "hello""#,
                              with: #""message": ["# + String(repeating: "0,", count: 256) + "0]")
    let bytes = Data(proposal.utf8)
    #expect(projectDraft(bytes) == .refusal(.malformed("ARRAY_ELEMENTS")))
    let output = try invoke(["draft", "preview"], input: bytes)
    let expected = """
    Draft refused. Reduce the number of items in the JSON arrays.
    Registration, approval, signing and launch are unavailable for local drafts.

    """
    #expect(output.status == 1)
    #expect(output.bytes == Data(expected.utf8))
    #expect(output.error.isEmpty)
}

@MainActor
@Test func viewerReceivesOnlyExplicitDraftPipe() throws {
    for bytes in [DraftBrowser.hello, Data([0xff])] {
        let pipe = Pipe()
        try pipe.fileHandleForWriting.write(contentsOf: bytes)
        try pipe.fileHandleForWriting.close()
        let input = pipe.fileHandleForReading.fileDescriptor
        #expect(DraftModel.initial(arguments: [], input: input).pendingDraft == nil)
        let model = DraftModel.initial(arguments: ["--draft-stdin"], input: input)
        #expect(model.pendingDraft == projectDraft(bytes))
        #expect(model.browser.state == .empty && model.browser.history.isEmpty)
    }
}
