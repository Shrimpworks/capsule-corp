import Foundation
import Testing

// Tripwires for direct source changes, not a proof about runtime behaviour.
@Test func localDraftBoundary() throws {
    let sources = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
        .deletingLastPathComponent().deletingLastPathComponent().appending(path: "Sources")
    let files = try #require(FileManager.default.enumerator(at: sources, includingPropertiesForKeys: nil,
                                                           errorHandler: { url, _ in
        Issue.record("Cannot inspect \(url.lastPathComponent)")
        return false
    }))
    let forbidden = [
        #"\b(?:Security|CoreData|SwiftData|Network|NSXPC\w*|XPC\w*|xpc_\w*|Keychain\w*|Sec[A-Z]\w*|LAContext|LocalAuthentication)\b"#,
        #"\b(?:PrivateKey|signature|HMAC|SecureEnclave|sign\w*Data)\b"#,
        #"\b(?:URLSession\w*|NSURLSession\w*|URLRequest|NSURLConnection|URLProtocol|NW\w+|socket|connect|getaddrinfo|openURL)\b"#,
        #"\b(?:UserDefaults|AppStorage|SceneStorage|NSPersistent\w*|NSManaged\w*|ModelContainer|ModelContext|FileManager|sqlite3\w*)\b"#,
        #"\b(?:OutputStream|O_WRONLY|O_RDWR|O_CREAT|O_TRUNC|O_APPEND|forWritingTo|forUpdating|createFile|fopen|pwrite|writeToFile)\b"#,
        #"\b(?:Process|NSTask|NSWorkspace|posix_spawn\w*|exec[lv]\w*|system|dlopen|dlsym)\s*[.(]"#,
        #"\b(?:approve|register|submit|sign|launch|execute|run)\w*\s*\("#,
        #"(?i)"(?:approve|run|register|submit|sign|launch|execute)\b"#,
        #"\b(?:executableURL|arguments)\s*=(?!=)"#,
        #"\bwrite\s*\("#,
    ]
    var targets = Set<String>()
    for case let url as URL in files where url.pathExtension == "swift" {
        targets.insert(url.deletingLastPathComponent().lastPathComponent)
        let source = try String(contentsOf: url, encoding: .utf8)
        for line in source.split(separator: "\n") where line.contains("import ") {
            #expect(["import Foundation", "import SwiftUI", "import Observation", "import CryptoKit",
                     "import CapsuleDraftCore", "import Darwin"].contains(String(line)), "\(url.lastPathComponent): \(line)")
        }
        if url.lastPathComponent == "CLI.swift" {
            #expect(source.contains("private enum Action: String { case validate, preview, open }"))
        }
        // Exempt only the CLI parser, standard streams, fixed viewer pipe and in-memory JSON encoder.
        let allowed = exceptions[url.lastPathComponent] ?? []
        let checked = source.components(separatedBy: "\n")
            .filter { !allowed.contains($0.trimmingCharacters(in: .whitespaces)) }
            .joined(separator: "\n")
        for pattern in forbidden {
            let match = checked.range(of: pattern, options: .regularExpression)
            if let match {
                Issue.record("\(url.lastPathComponent): review \(checked[match])")
            }
        }
    }
    #expect(targets.isSuperset(of: ["CapsuleApp", "capsule", "CapsuleDraftCore"]))
}

private let exceptions: [String: Set<String>] = [
    "CLI.swift": [
        "static func run(_ arguments: [String], stdin: FileHandle = .standardInput,",
        "let viewer = Process()",
        #"viewer.executableURL = executable.deletingLastPathComponent().appending(path: "CapsuleApp")"#,
        #"viewer.arguments = ["--draft-stdin"]"#,
        "try viewer.run()",
        "try output.write(contentsOf: bytes)",
        "let (status, output) = try run(Array(CommandLine.arguments.dropFirst()))",
        "try FileHandle.standardOutput.write(contentsOf: output)",
        #"FileHandle.standardError.write(Data((message + "\n").utf8))"#,
    ],
    "Proposal.swift": [
        "try canonical.write(input)",
        "mutating func write(_ value: JSONValue) throws(DraftRefusal) {",
        "try write(item)",
        "try write(pair.1)",
    ],
]
