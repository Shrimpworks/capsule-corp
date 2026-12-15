import CryptoKit
import Foundation

private let versionID = "capsule.draft-projection/v0"

public enum DraftResult: Equatable, Sendable, Encodable {
    case draft(DraftProjection)
    case refusal(DraftRefusal)

    public func encode(to encoder: Encoder) throws {
        switch self {
        case .draft(let draft): try draft.encode(to: encoder)
        case .refusal(let refusal): try refusal.encode(to: encoder)
        }
    }
}

public struct DraftRefusal: Codable, Equatable, Error, Sendable {
    public let version: String
    public let kind: String
    public let classification: String
    public let code: String

    init(_ classification: String, _ code: String) {
        version = versionID
        kind = "refusal"
        self.classification = classification
        self.code = code
    }

    static func malformed(_ code: String) -> Self { Self("MALFORMED", code) }
    static func schema(_ code: String) -> Self { Self("SCHEMA", code) }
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
    public struct Source: Codable, Equatable, Sendable {
        public let entrypoint: String
        public let display: String
        public let byteLength: Int
        public let sha256: String
    }

    public struct Capabilities: Codable, Equatable, Sendable {
        public let inlineJsonInput: String
        public let inlineJsonOutput: String
    }

    public struct Limits: Codable, Equatable, Sendable {
        public let wallTimeMs: Int
        public let wallTimeOrigin: String
        public let outputMaxBytes: Int
    }

    public let version: String
    public let kind: String
    public let status: String
    public let runtimeProfile: String
    public let source: Source
    public let input: Commitment
    public let requestedCapabilities: Capabilities
    public let limits: Limits
    public let unavailableReason: String

    public static let localReason =
        "Registration, approval, signing and launch are unavailable for local drafts."

    init(source: Data, input: Data, wall: Int?, output: Int) {
        version = versionID
        kind = "draft"
        status = "Unregistered draft"
        runtimeProfile = "bun-data@1"
        self.source = Source(entrypoint: "main.mjs", display: Self.escapeSource(source),
                             byteLength: source.count, sha256: Commitment(source).sha256)
        self.input = Commitment(input)
        requestedCapabilities = Capabilities(inlineJsonInput: "primary-data", inlineJsonOutput: "transformed-json")
        limits = Limits(wallTimeMs: wall ?? 5000, wallTimeOrigin: wall == nil ? "trusted-default" : "requested",
                        outputMaxBytes: output)
        unavailableReason = Self.localReason
    }

    // ADR-0043 bytewise ASCII for already validated source bytes.
    private static func escapeSource(_ bytes: Data) -> String {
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
