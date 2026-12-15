import Foundation
import Testing
@testable import CapsuleDraftCore

private let source = Data("export default function (input) { return input; }\n".utf8)
private let input = Data(#"{"message":"hello"}"#.utf8)

@Test func publicExample() throws {
    var browser = DraftBrowser()
    #expect(browser.state == .empty)
    browser.openExample()
    guard case .valid(let draft) = browser.state else {
        Issue.record("Missing Hello projection")
        return
    }
    #expect(draft.source.byteLength == 50)
    #expect(draft.source.sha256 == "af51632fb076ba7d75a6f99652b02b1c6bb1356f25399812356d78add4fbcebf")
    #expect(draft.escapedSource == #"export default function (input) { return input; }\n"#)
    #expect(draft.input.byteLength == 19)
    #expect(draft.input.sha256 == "9b2d43affbf49a367028df2e1414f84c0e099ac98c3d54a8a80157fd7771af25")
    #expect(draft.runtimeProfile == "bun-data@1")
    #expect(draft.inputSlot == "primary-data")
    #expect(draft.outputSlot == "transformed-json")
    #expect(draft.wallTimeMs == 5000)
    #expect(draft.outputMaxJsonBytes == 65536)
    let encoded = try JSONEncoder().encode(draft)
    #expect(try JSONDecoder().decode(DraftProjection.self, from: encoded) == draft)
    browser.dismiss()
    #expect(browser.state == .empty)
    browser.openExample()
    #expect(browser.state == .valid(draft))
}

@Test func refusalClearsDetails() throws {
    var browser = DraftBrowser()
    for (bytes, reason): (Data, DraftRefusal) in [
        (Data([0xff]), .sourceUTF8),
        (Data([0xef, 0xbb, 0xbf]) + source, .sourceBOM),
        (Data(repeating: 65, count: 262_145), .sourceBytes),
        (source.dropLast(), .unexpectedSource),
    ] {
        browser.openExample()
        browser.open(source: bytes, input: input)
        #expect(browser.state == .invalid(reason))
        let encoded = try JSONEncoder().encode(reason)
        #expect(try JSONDecoder().decode(DraftRefusal.self, from: encoded) == reason)
        browser.dismiss()
        #expect(browser.state == .empty)
    }
    browser.open(source: source, input: input + Data([10]))
    #expect(browser.state == .invalid(.unexpectedInput))
    browser.openExample()
    browser.open(source: source, input: nil)
    #expect(browser.state == .unavailable)
    browser.dismiss()
    #expect(browser.state == .empty)
}

@Test func bytewiseASCII() throws {
    let bytes = Data(" \\ \n\r\t<>&\"'\u{60}\u{0}\u{7f}é\u{202e}".utf8)
    #expect(try DraftProjection.escapeSource(bytes) ==
            #" \\ \n\r\t\x3c\x3e\x26\x22\x27\x60\x00\x7f\xc3\xa9\xe2\x80\xae"#)
    let maximum = Data(repeating: 0, count: 262_144)
    #expect(try DraftProjection.escapeSource(maximum).utf8.count == 1_048_576)
}

@Test(.disabled("Pending W0 schemas/conformance/draft-projection-v0/ known answers"))
func typeScriptParity() {}

// Test-only repository read. The app never looks up files outside its binary.
@Test func embeddedBytesMatchPublicProposal() throws {
    let root = URL(fileURLWithPath: #filePath)
        .deletingLastPathComponent().deletingLastPathComponent()
        .deletingLastPathComponent().deletingLastPathComponent()
    let data = try Data(contentsOf: root.appending(path: "examples/jobs/hello.proposal.json"))
    let proposal = try #require(JSONSerialization.jsonObject(with: data) as? [String: Any])
    let bundle = try #require(proposal["source"] as? [String: Any])
    let files = try #require(bundle["files"] as? [String: String])
    #expect(bundle["entrypoint"] as? String == "main.mjs")
    #expect(files.count == 1)
    #expect(Data(try #require(files["main.mjs"]).utf8) == source)
    let primary = try #require(proposal["input"] as? [String: Any])
    let value = try #require(primary["value"])
    #expect(try JSONSerialization.data(withJSONObject: value, options: .sortedKeys) == input)
    let limits = try #require(proposal["requestedLimits"] as? [String: Int])
    let outputs = try #require(proposal["outputs"] as? [[String: Any]])
    #expect(outputs.count == 1)
    let output = try #require(outputs.first)
    let draft = try DraftProjection.hello(source: source, input: input)
    #expect(proposal["runtimeProfile"] as? String == draft.runtimeProfile)
    #expect(primary["slot"] as? String == draft.inputSlot)
    #expect(primary["kind"] as? String == "inline-json")
    #expect(output["slot"] as? String == draft.outputSlot)
    #expect(output["kind"] as? String == "inline-json")
    #expect(output["maxBytes"] as? Int == draft.outputMaxJsonBytes)
    #expect(limits["wallTimeMs"] == draft.wallTimeMs)
}
