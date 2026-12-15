import Foundation

package let proposalByteLimit = 2_097_152

package func checkProposalSize(_ size: Int) throws(DraftRefusal) {
    guard size <= proposalByteLimit else { throw .malformed("RAW_BYTES") }
}

enum JSONValue {
    case object([(String, JSONValue)])
    case array([JSONValue])
    case string(String)
    case integer(Int)
    case literal(String)
}

// Foundation object decoding can collapse duplicate keys and numeric spellings.
// Mirror strict-job-proposal-json.ts before interpreting any proposal fields.
struct ProposalJSON {
    private var bytes: ArraySlice<UInt8>
    private var nodes = 0
    private var members = 0
    private var elements = 0
    private var textBytes = 0
    private static let textLimit = 1_572_864

    init(_ data: Data) throws(DraftRefusal) {
        try checkProposalSize(data.count)
        guard !data.starts(with: [0xef, 0xbb, 0xbf]) else { throw .malformed("UTF8_BOM") }
        guard String(data: data, encoding: .utf8) != nil else { throw .malformed("UTF8") }
        bytes = Array(data)[...]
    }

    mutating func parse() throws(DraftRefusal) -> JSONValue {
        whitespace()
        guard !bytes.isEmpty else { throw .malformed("EMPTY") }
        let result = try value(path: [])
        whitespace()
        guard bytes.isEmpty else { throw .malformed("TRAILING_DATA") }
        return result
    }

    private mutating func whitespace() {
        while let b = bytes.first, b == 32 || b == 9 || b == 10 || b == 13 {
            bytes.removeFirst()
        }
    }

    private mutating func take(_ byte: UInt8) -> Bool {
        guard bytes.first == byte else { return false }
        bytes.removeFirst()
        return true
    }

    private mutating func value(path: [String]) throws(DraftRefusal) -> JSONValue {
        guard path.count < 32 else { throw .malformed("DEPTH") }
        nodes += 1
        guard nodes <= 8193 else { throw .malformed("NODES") }
        if take(123) { return try object(path: path) }
        if take(91) { return try array(path: path) }
        if take(34) {
            let source = path.count == 3 && path.starts(with: ["source", "files"])
            return .string(try string(limit: source ? Self.textLimit : 65_536))
        }
        for word in ["true", "false", "null"] where bytes.starts(with: word.utf8) {
            bytes.removeFirst(word.utf8.count)
            return .literal(word)
        }
        if bytes.first == 45 || digit { return .integer(try integer()) }
        throw .malformed("SYNTAX")
    }

    private mutating func object(path: [String]) throws(DraftRefusal) -> JSONValue {
        var fields: [(String, JSONValue)] = []
        // Swift String equality normalizes Unicode. JSON keys require exact bytes.
        var keys = Set<Data>()
        let limit = path == ["source", "files"] ? Self.textLimit : 128
        whitespace()
        if take(125) { return .object([]) }
        repeat {
            whitespace()
            members += 1
            guard fields.count < 256 else { throw .malformed("OBJECT_MEMBERS") }
            guard members <= 4096 else { throw .malformed("TOTAL_MEMBERS") }
            guard take(34) else { throw .malformed("SYNTAX") }
            let key = try string(limit: limit, key: true)
            guard keys.insert(Data(key.utf8)).inserted else { throw .malformed("DUPLICATE_KEY") }
            whitespace()
            guard take(58) else { throw .malformed("SYNTAX") }
            whitespace()
            fields.append((key, try value(path: path + [key])))
            whitespace()
        } while take(44)
        guard take(125) else { throw .malformed("SYNTAX") }
        return .object(fields)
    }

    private mutating func array(path: [String]) throws(DraftRefusal) -> JSONValue {
        var items: [JSONValue] = []
        whitespace()
        if take(93) { return .array([]) }
        repeat {
            whitespace()
            elements += 1
            guard items.count < 256 else { throw .malformed("ARRAY_ELEMENTS") }
            guard elements <= 4096 else { throw .malformed("TOTAL_ELEMENTS") }
            items.append(try value(path: path + [String(items.count)]))
            whitespace()
        } while take(44)
        guard take(93) else { throw .malformed("SYNTAX") }
        return .array(items)
    }

    private var digit: Bool { (48...57).contains(bytes.first ?? 0) }

    private mutating func integer() throws(DraftRefusal) -> Int {
        let original = bytes
        let negative = take(45)
        guard digit else { throw .malformed("INTEGER_GRAMMAR") }
        if take(48) {
            guard !negative && !digit else { throw .malformed("INTEGER_GRAMMAR") }
        } else {
            while digit { bytes.removeFirst() }
        }
        if let next = bytes.first, ".eE".utf8.contains(next) { throw .malformed("INTEGER_GRAMMAR") }
        let count = original.count - bytes.count
        guard count <= 17 else { throw .malformed("INTEGER_RANGE") }
        let token = original.prefix(count)
        guard let number = Int(String(decoding: token, as: UTF8.self)),
              number.magnitude <= 9_007_199_254_740_991 else { throw .malformed("INTEGER_RANGE") }
        return number
    }

    private mutating func string(limit: Int, key: Bool = false) throws(DraftRefusal) -> String {
        var result = [UInt8]()
        while let b = bytes.popFirst() {
            switch b {
            case 34:
                textBytes += result.count
                return String(decoding: result, as: UTF8.self)
            case 92: try escape(into: &result)
            case 0...31: throw .malformed("SYNTAX")
            default:
                result.append(b)
                // The document is valid UTF-8. Check both budgets at scalar
                // boundaries so a simultaneous overflow has the oracle's code.
                if b >= 0xc0 {
                    while let next = bytes.first, next & 0xc0 == 0x80 {
                        result.append(bytes.removeFirst())
                    }
                }
            }
            guard result.count <= limit else { throw .malformed(key ? "KEY_BYTES" : "STRING_BYTES") }
            guard textBytes + result.count <= Self.textLimit else { throw .malformed("DECODED_TEXT") }
        }
        throw .malformed("SYNTAX")
    }

    private mutating func escape(into result: inout [UInt8]) throws(DraftRefusal) {
        guard let byte = bytes.popFirst() else { throw .malformed("SYNTAX") }
        switch byte {
        case 34, 47, 92: result.append(byte)
        case 98: result.append(8)
        case 102: result.append(12)
        case 110: result.append(10)
        case 114: result.append(13)
        case 116: result.append(9)
        case 117:
            var code = try hexUnit()
            if (0xd800...0xdbff).contains(code) {
                guard take(92), take(117) else { throw .malformed("SURROGATE") }
                let low = try hexUnit()
                guard (0xdc00...0xdfff).contains(low) else { throw .malformed("SURROGATE") }
                code = 0x10000 + (code - 0xd800) * 1024 + (low - 0xdc00)
            }
            guard let scalar = Unicode.Scalar(code) else { throw .malformed("SURROGATE") }
            result += scalar.utf8
        default: throw .malformed("SYNTAX")
        }
    }

    private mutating func hexUnit() throws(DraftRefusal) -> Int {
        var code = 0
        for _ in 0..<4 {
            guard let digit = bytes.popFirst() else { throw .malformed("SYNTAX") }
            code *= 16
            switch digit {
            case 48...57: code += Int(digit) - 48
            case 65...70: code += Int(digit) - 55
            case 97...102: code += Int(digit) - 87
            default: throw .malformed("SYNTAX")
            }
        }
        return code
    }
}
