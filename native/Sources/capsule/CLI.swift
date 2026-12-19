import CapsuleDraftCore
import Darwin
import Foundation

@main
enum CLI {
    private enum Action: String { case validate, preview, open }
    private enum Failure: Error { case usage, viewer }

    static func main() {
        do {
            let (status, output) = try run(Array(CommandLine.arguments.dropFirst()))
            try FileHandle.standardOutput.write(contentsOf: output)
            exit(status)
        } catch Failure.usage {
            fail("Usage: capsule draft (validate|preview) [--json] [file]\n       capsule draft open <file>")
        } catch let error as ProposalReadError {
            fail(error.localizedDescription)
        } catch Failure.viewer {
            fail("Cannot open the draft viewer. Build the CLI and viewer together with pnpm native:app.")
        } catch {
            fail("Cannot read proposal or write draft. Use stdin or one readable regular file.")
        }
    }

    private static func fail(_ message: String) -> Never {
        FileHandle.standardError.write(Data((message + "\n").utf8))
        exit(2)
    }

    static func run(_ arguments: [String], stdin: FileHandle = .standardInput,
                    send: (Data) throws -> Void = openViewer) throws -> (Int32, Data) {
        guard arguments.count >= 2, arguments[0] == "draft",
              let action = Action(rawValue: arguments[1]) else { throw Failure.usage }
        var json = false
        var path: String?
        for argument in arguments.dropFirst(2) {
            if argument == "--json", !json {
                json = true
            } else if !argument.isEmpty, !argument.hasPrefix("-"), path == nil {
                path = argument
            } else {
                throw Failure.usage
            }
        }

        guard action != .open || (path != nil && !json) else { throw Failure.usage }
        let bytes: Data
        do {
            bytes = try path.map(readProposalFile) ?? readProposalBytes(stdin.fileDescriptor)
        } catch let refusal as DraftRefusal {
            return try response(.refusal(refusal), action, json)
        }
        let result = projectDraft(bytes)
        if action == .open {
            do { try send(bytes) } catch { throw Failure.viewer }
        }
        return try response(result, action, json)
    }

    private static func response(_ result: DraftResult, _ action: Action, _ json: Bool) throws -> (Int32, Data) {
        let status: Int32
        switch result {
        case .draft: status = 0
        case .refusal: status = 1
        }
        if json {
            let encoder = JSONEncoder()
            encoder.outputFormatting = [.sortedKeys, .withoutEscapingSlashes]
            return (status, try encoder.encode(result))
        }
        return (status, Data((render(result, action) + "\n").utf8))
    }

    // Only the companion viewer. No shell, path argument or proposal on disk.
    private static func openViewer(_ bytes: Data) throws {
        guard let executable = Bundle.main.executableURL else { throw Failure.viewer }
        let viewer = Process()
        viewer.executableURL = executable.deletingLastPathComponent().appending(path: "CapsuleApp")
        viewer.arguments = ["--draft-stdin"]
        let pipe = Pipe()
        viewer.standardInput = pipe
        viewer.standardOutput = FileHandle.nullDevice
        viewer.standardError = FileHandle.nullDevice
        let output = pipe.fileHandleForWriting
        defer { try? output.close() }
        guard fcntl(output.fileDescriptor, F_SETNOSIGPIPE, 1) == 0 else { throw Failure.viewer }
        try viewer.run()
        try output.write(contentsOf: bytes)
    }

    private static func render(_ result: DraftResult, _ action: Action) -> String {
        switch result {
        case .refusal(let reason):
            let guidance = switch reason.code {
            case "RAW_BYTES":
                "Reduce the proposal to \(proposalByteLimit) bytes or fewer."
            case "DEPTH":
                "Reduce the nesting of JSON arrays and objects."
            case "ARRAY_ELEMENTS", "TOTAL_ELEMENTS":
                "Reduce the number of items in the JSON arrays."
            case "OBJECT_MEMBERS", "TOTAL_MEMBERS", "NODES":
                "Reduce the number of fields and values in the proposal."
            case "KEY_BYTES", "STRING_BYTES", "DECODED_TEXT":
                "Shorten JSON keys or strings to fit the proposal text limits."
            case "INTEGER_RANGE":
                "Use integers between -9007199254740991 and 9007199254740991."
            case "INTEGER_GRAMMAR":
                "Use whole numbers without exponents, decimal points, leading zeros or negative zero."
            case "UTF8_BOM":
                "Remove the byte order mark at the start of the proposal."
            case "SOURCE_FILE_BYTES":
                "Check that main.mjs is valid UTF-8 without a byte order mark and fits the source limit."
            case "INLINE_INPUT_BYTES":
                "Reduce the inline JSON input to fit the input limit."
            case "WALL_TIME_CEILING":
                "Lower the requested wall time to fit the preview limit."
            case "PROFILE_UNKNOWN":
                "Choose the supported bun-data@1 runtime profile."
            default:
                reason.classification == "MALFORMED"
                    ? "Check that the proposal is valid UTF-8 JSON with unique keys."
                    : "Check the proposal fields and limits against the Hello example."
            }
            return "Draft refused. \(guidance)\n\(DraftProjection.localReason)"
        case .draft(let draft):
            guard action == .preview else { return "\(draft.status)\n\(draft.unavailableReason)" }
            return """
            \(draft.status) — \(draft.runtimeProfile)
            \(draft.unavailableReason)
            \(draft.source.entrypoint): \(draft.source.byteLength) bytes, SHA-256 \(draft.source.sha256)
            Inline JSON input: \(draft.input.byteLength) bytes, SHA-256 \(draft.input.sha256)
            Requested input: \(draft.requestedCapabilities.inlineJsonInput)
            Requested output: \(draft.requestedCapabilities.inlineJsonOutput)
            Wall time: \(draft.limits.wallTimeMs) ms (\(draft.limits.wallTimeOrigin))
            Output limit: \(draft.limits.outputMaxBytes) bytes
            Escaped source: \(draft.source.display)
            """
        }
    }
}
