import Foundation

/// Inspect untrusted bytes locally. No registration, file lookup or execution.
public func projectDraft(_ bytes: Data) -> DraftResult {
    do {
        var parser = try ProposalJSON(bytes)
        return .draft(try parser.parse().project())
    } catch {
        return .refusal(error)
    }
}

private extension Dictionary where Key == String, Value == JSONValue {
    func required(_ key: String) throws(DraftRefusal) -> JSONValue {
        guard let value = self[key] else { throw .schema("MISSING_FIELD") }
        return value
    }
}

extension JSONValue {
    private func object(_ error: String = "FIELD_TYPE") throws(DraftRefusal) -> [(String, JSONValue)] {
        guard case .object(let pairs) = self else { throw .schema(error) }
        return pairs
    }

    private func fields(_ required: [String], optional: [String] = [], root: Bool = false)
        throws(DraftRefusal) -> [String: JSONValue]
    {
        let pairs = try object(root ? "ROOT_TYPE" : "FIELD_TYPE")
        let allowed = required + optional
        var result: [String: JSONValue] = [:]
        for (key, value) in pairs where allowed.contains(where: { $0.utf8.elementsEqual(key.utf8) }) {
            result[key] = value
        }
        guard required.allSatisfy({ result[$0] != nil }) else { throw .schema("MISSING_FIELD") }
        guard result.count == pairs.count else { throw DraftRefusal("UNSUPPORTED", "UNKNOWN_FIELD") }
        return result
    }

    private func text() throws(DraftRefusal) -> String {
        guard case .string(let value) = self else { throw .schema("FIELD_TYPE") }
        return value
    }

    private func positive() throws(DraftRefusal) -> Int {
        guard case .integer(let value) = self else { throw .schema("FIELD_TYPE") }
        guard value > 0 else { throw .schema("POSITIVE_INTEGER") }
        return value
    }

    private func slot(input: Bool) throws(DraftRefusal) -> [String: JSONValue] {
        let values = try fields(["slot", "kind", input ? "value" : "maxBytes"])
        let slot = try values.required("slot").text()
        let primary = "primary-data"
        let transformed = "transformed-json"
        guard slot == (input ? primary : transformed) else {
            if slot == (input ? transformed : primary) {
                throw DraftRefusal("DOMAIN", input ? "INPUT_SLOT_DOMAIN" : "OUTPUT_SLOT_DOMAIN")
            }
            throw .schema(input ? "INPUT_SLOT" : "OUTPUT_SLOT")
        }
        guard try values.required("kind").text() == "inline-json" else {
            throw DraftRefusal("UNSUPPORTED", "FIELD_VALUE")
        }
        return values
    }

    private func validateLabels() throws(DraftRefusal) {
        let labels = try object()
        guard labels.count <= 8 else { throw .schema("LABELS") }
        // Object.entries visits array indices first. Every such label is
        // invalid, even if an earlier non-index key has a non-string value.
        for (key, _) in labels {
            if let index = UInt32(key), index < UInt32.max, String(index) == key {
                throw .schema("LABELS")
            }
        }
        for (key, value) in labels {
            guard key.utf8.allSatisfy({ $0 < 128 }), key.wholeMatch(of: /[a-z][a-z0-9-]{0,31}/) != nil else { throw .schema("LABELS") }
            let text = try value.text()
            guard text.utf8.count <= 128 && text.utf8.allSatisfy({ (32...126).contains($0) })
            else { throw .schema("LABELS") }
        }
    }

    // Preserve the oracle's first failure: finish schema checks before resolution.
    func project() throws(DraftRefusal) -> DraftProjection {
        let root = try fields(
            ["apiVersion", "kind", "source", "runtimeProfile", "input", "requestedLimits", "outputs"],
            optional: ["labels"], root: true)
        guard try root.required("apiVersion").text() == "capsule.dev/v0" else {
            throw DraftRefusal("UNSUPPORTED", "OBJECT_VERSION")
        }
        guard try root.required("kind").text() == "JobProposal" else { throw DraftRefusal("DOMAIN", "OBJECT_TYPE") }
        let source = try root.required("source").fields(["entrypoint", "files"])
        guard try source.required("entrypoint").text() == "main.mjs" else {
            throw DraftRefusal("DOMAIN", "SOURCE_ENTRYPOINT")
        }
        let files = try source.required("files").object()
        guard files.count == 1, files[0].0 == "main.mjs" else { throw .schema("FIELD_VALUE") }
        let content = try files[0].1.text()
        let profile = try root.required("runtimeProfile").text()
        guard profile.utf8.count <= 128, profile.utf8.allSatisfy({ $0 < 128 }),
              profile.wholeMatch(of: /[a-z][a-z0-9-]*@[1-9][0-9]*/) != nil
        else { throw .schema("RUNTIME_PROFILE_ALIAS") }
        let input = try root.required("input").slot(input: true).required("value")
        try input.validateKeys()
        let limits = try root.required("requestedLimits").fields([], optional: ["wallTimeMs"])
        let wall = try limits["wallTimeMs"]?.positive()
        guard case .array(let outputs) = try root.required("outputs"), outputs.count == 1 else { throw .schema("FIELD_VALUE") }
        let output = try outputs[0].slot(input: false).required("maxBytes").positive()
        try root["labels"]?.validateLabels()

        guard content.utf8.count <= 262_144, !content.utf8.starts(with: [0xef, 0xbb, 0xbf])
        else { throw DraftRefusal("SEMANTIC", "SOURCE_FILE_BYTES") }
        var canonical = CanonicalInput()
        try canonical.write(input)
        guard profile == "bun-data@1" else { throw DraftRefusal("BINDING", "PROFILE_UNKNOWN") }
        if let wall, wall > 10_000 { throw DraftRefusal("POLICY", "WALL_TIME_CEILING") }
        return DraftProjection(source: Data(content.utf8), input: canonical.bytes, wall: wall, output: output)
    }

    private func validateKeys() throws(DraftRefusal) {
        switch self {
        case .object(let pairs):
            for (key, value) in pairs {
                guard key.utf8.allSatisfy({ $0 < 128 }),
                      key.wholeMatch(of: /[A-Za-z0-9][A-Za-z0-9_.-]{0,127}/) != nil
                else { throw .schema("INLINE_JSON_KEY") }
                try value.validateKeys()
            }
        case .array(let items):
            for item in items { try item.validateKeys() }
        default: break
        }
    }
}

private struct CanonicalInput {
    private(set) var bytes = Data()
    private static let hex = Array("0123456789abcdef".utf8)

    private mutating func append(_ byte: UInt8) throws(DraftRefusal) {
        guard bytes.count < 262_144 else { throw DraftRefusal("SEMANTIC", "INLINE_INPUT_BYTES") }
        bytes.append(byte)
    }

    private mutating func quoted(_ text: String) throws(DraftRefusal) {
        try append(34)
        for byte in text.utf8 {
            switch byte {
            case 34, 92:
                try append(92)
                try append(byte)
            case 0...31:
                for b in "\\u00".utf8 { try append(b) }
                try append(Self.hex[Int(byte >> 4)])
                try append(Self.hex[Int(byte & 15)])
            default: try append(byte)
            }
        }
        try append(34)
    }

    mutating func write(_ value: JSONValue) throws(DraftRefusal) {
        switch value {
        case .string(let text): try quoted(text)
        case .literal(let word):
            for b in word.utf8 { try append(b) }
        case .integer(let number):
            for b in String(number).utf8 { try append(b) }
        case .array(let items):
            try append(91)
            for (index, item) in items.enumerated() {
                if index > 0 { try append(44) }
                try write(item)
            }
            try append(93)
        case .object(let pairs):
            try append(123)
            for (index, pair) in pairs.sorted(by: { $0.0 < $1.0 }).enumerated() {
                if index > 0 { try append(44) }
                try quoted(pair.0)
                try append(58)
                try write(pair.1)
            }
            try append(125)
        }
    }
}
