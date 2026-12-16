import Foundation
import Testing
@testable import CapsuleDraftCore

private let repository = URL(fileURLWithPath: #filePath)
    .deletingLastPathComponent().deletingLastPathComponent()
    .deletingLastPathComponent().deletingLastPathComponent()

private let ids = [
    "hello", "empty", "malformed-json", "invalid-utf8", "duplicate-key", "escaped-source",
    "source-max", "source-over", "source-bom", "canonical-input", "input-max", "input-over",
    "default-wall", "max-wall", "over-wall", "zero-wall", "unknown-profile", "host-path",
    "extra-file", "packages", "network", "registration",
]

private func fixtures() throws -> [[String: Any]] {
    let path = "schemas/conformance/draft-projection-v0/cases.json"
    let bytes = try Data(contentsOf: repository.appending(path: path))
    return try #require(JSONSerialization.jsonObject(with: bytes) as? [[String: Any]])
}

@Test func corpusInventory() throws {
    let cases = try fixtures()
    #expect(cases.count == 22)
    #expect(cases.compactMap { $0["id"] as? String }.sorted() == ids.sorted())
}

// Compare complete, key-sorted UTF-8 output bytes. Decoding expected into the
// Swift model would silently ignore additional fields and normalize equality.
@Test(arguments: ids)
func typeScriptParity(id: String) throws {
    let row = try #require(try fixtures().first { $0["id"] as? String == id })
    let encoded = try #require(row["proposalBase64"] as? String)
    let proposal = try #require(Data(base64Encoded: encoded))
    let expected = try #require(row["expected"] as? [String: Any])
    let answer = try JSONSerialization.data(withJSONObject: expected, options: [.sortedKeys, .withoutEscapingSlashes])
    let encoder = JSONEncoder()
    encoder.outputFormatting = [.sortedKeys, .withoutEscapingSlashes]
    let actual = try encoder.encode(projectDraft(proposal))
    #expect(actual == answer, "Result mismatch for \(id)")
}

@Test func publicExample() throws {
    let bytes = try Data(contentsOf: repository.appending(path: "examples/jobs/hello.proposal.json"))
    #expect(bytes == DraftBrowser.hello)
    var browser = DraftBrowser()
    #expect(browser.state == .empty)
    browser.openExample()
    guard case .valid(let draft) = browser.state else {
        Issue.record("Missing Hello projection")
        return
    }
    #expect(projectDraft(bytes) == .draft(draft))
    #expect(draft.status == "Unregistered draft")
    #expect(draft.source.byteLength == 50)
    #expect(draft.input.byteLength == 19)
    browser.open(Data([0xff]))
    #expect(browser.state == .invalid(.malformed("UTF8")))
    browser.dismiss()
    #expect(browser.state == .empty)
    browser.openExample()
    browser.open(nil)
    #expect(browser.state == .unavailable)
    browser.dismiss()
    #expect(browser.state == .empty)
    browser.openExample()
    #expect(browser.state == .valid(draft))
}

@Test func strictRawBoundary() {
    for (raw, reason) in [
        (#"{"a":0,"\u0061":1}"#, "DUPLICATE_KEY"),
        (#""\ud800""#, "SURROGATE"), (#""\udc00""#, "SURROGATE"),
        (#""\u0XX0""#, "SYNTAX"), ("true false", "TRAILING_DATA"),
        ("-0", "INTEGER_GRAMMAR"), ("01", "INTEGER_GRAMMAR"), ("1.0", "INTEGER_GRAMMAR"),
        ("1e2", "INTEGER_GRAMMAR"), ("9007199254740992", "INTEGER_RANGE"),
        (String(repeating: "[", count: 32), "DEPTH"),
        (String(repeating: " ", count: 2_097_153), "RAW_BYTES"),
        ("\"" + String(repeating: "x", count: 65_537), "STRING_BYTES"),
        ("\u{feff}{}", "UTF8_BOM"),
    ] {
        #expect(projectDraft(Data(raw.utf8)) == .refusal(.malformed(reason)))
    }
}

@Test func projectionMutations() {
    let hello = String(decoding: DraftBrowser.hello, as: UTF8.self)
    func replacing(_ original: String, with replacement: String) -> DraftResult {
        guard let range = hello.range(of: original) else {
            Issue.record("Missing mutation target")
            return .refusal(.malformed("EMPTY"))
        }
        return projectDraft(Data(hello.replacingCharacters(in: range, with: replacement).utf8))
    }

    #expect(replacing("hello", with: #"\ud83d\ude00"#) == replacing("hello", with: "😀"))
    #expect(replacing("hello", with: "é") != replacing("hello", with: "e\u{301}"))
    #expect(replacing("5000", with: "5000, \"network\":true") ==
            .refusal(DraftRefusal("UNSUPPORTED", "UNKNOWN_FIELD")))
    #expect(replacing("65536", with: "0") == .refusal(.schema("POSITIVE_INTEGER")))
    guard case .draft(let draft) = replacing("65536", with: "9007199254740991") else {
        Issue.record("Expected the exact largest safe output limit")
        return
    }
    #expect(draft.limits.outputMaxBytes == 9_007_199_254_740_991)
}

@Test func firstRefusalOrder() {
    let hello = String(decoding: DraftBrowser.hello, as: UTF8.self)
    let labels = hello.replacingOccurrences(of: #""example": "hello""#, with: #""a":1,"0":"x""#)
    #expect(projectDraft(Data(labels.utf8)) == .refusal(.schema("LABELS")))

    // The four keys occupy 13 bytes. The last scalar crosses both limits.
    let padding = String(repeating: "a", count: 1_572_864 - 13 - 65_535)
    let prefix = String(repeating: "b", count: 65_535)
    let raw = #"{"source":{"files":{"x":"\#(padding)"}},"y":"\#(prefix)😀"}"#
    #expect(projectDraft(Data(raw.utf8)) == .refusal(.malformed("STRING_BYTES")))
}
