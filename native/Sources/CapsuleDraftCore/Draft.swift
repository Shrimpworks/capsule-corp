import CryptoKit
import Foundation

public enum DraftRefusal: String, Codable, Error, Sendable {
    case sourceBytes, sourceBOM, sourceUTF8, unexpectedSource, unexpectedInput
}

public struct Commitment: Codable, Equatable, Sendable {
    public let byteLength: Int
    public let sha256: String

    init(_ bytes: Data) {
        byteLength = bytes.count
        sha256 = SHA256.hash(data: bytes).map { String(format: "%02x", $0) }.joined()
    }
}

public struct DraftProjection: Codable, Equatable, Sendable {
    public let source: Commitment
    public let escapedSource: String
    public let input: Commitment
    public let runtimeProfile: String
    public let inputSlot: String
    public let outputSlot: String
    public let wallTimeMs: Int
    public let outputMaxJsonBytes: Int

    // Only the fixed public example is supported. Its JSON is already canonical.
    static func hello(source: Data, input: Data) throws(DraftRefusal) -> Self {
        let escaped = try escapeSource(source)
        let content = Commitment(source)
        guard content.sha256 == "af51632fb076ba7d75a6f99652b02b1c6bb1356f25399812356d78add4fbcebf"
        else { throw .unexpectedSource }
        guard input == Data(#"{"message":"hello"}"#.utf8) else { throw .unexpectedInput }
        return Self(
            source: content, escapedSource: escaped, input: Commitment(input),
            runtimeProfile: "bun-data@1", inputSlot: "primary-data",
            outputSlot: "transformed-json", wallTimeMs: 5000, outputMaxJsonBytes: 65536
        )
    }

    // ADR-0043 bytewise ASCII. Never normalize, repair or re-encode source text.
    static func escapeSource(_ bytes: Data) throws(DraftRefusal) -> String {
        guard bytes.count <= 262_144 else { throw .sourceBytes }
        guard !bytes.starts(with: [0xef, 0xbb, 0xbf]) else { throw .sourceBOM }
        guard String(data: bytes, encoding: .utf8) != nil else { throw .sourceUTF8 }
        let hex = Array("0123456789abcdef".utf8)
        var result = [UInt8]()
        for byte in bytes {
            switch byte {
            case 92: result += [92, 92]
            case 10: result += [92, 110]
            case 13: result += [92, 114]
            case 9: result += [92, 116]
            case 34, 38, 39, 60, 62, 96, 0...31, 127...255:
                result += [92, 120, hex[Int(byte >> 4)], hex[Int(byte & 15)]]
            default: result.append(byte)
            }
        }
        return String(decoding: result, as: UTF8.self)
    }
}
