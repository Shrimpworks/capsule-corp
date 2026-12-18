import Darwin
import Foundation

package enum ProposalReadError: LocalizedError {
    case unreadable, nonRegular

    package var errorDescription: String? {
        switch self {
        case .unreadable: "Choose a readable file without symbolic links in its path."
        case .nonRegular: "Choose one regular file, not a directory, pipe or device."
        }
    }
}

package func readProposalFile(_ path: String) throws -> Data {
    guard !path.utf8.contains(0) else { throw ProposalReadError.unreadable }
    let fd = open(path, O_RDONLY | O_NOFOLLOW_ANY | O_NONBLOCK | O_CLOEXEC | O_NOCTTY)
    guard fd >= 0 else { throw ProposalReadError.unreadable }
    defer { close(fd) }
    var info = stat()
    guard fstat(fd, &info) == 0 else { throw ProposalReadError.unreadable }
    guard (info.st_mode & S_IFMT) == S_IFREG else { throw ProposalReadError.nonRegular }
    try checkProposalSize(Int(info.st_size))
    return try readProposalBytes(FileHandle(fileDescriptor: fd, closeOnDealloc: false))
}

// Bound streams and files that grow after fstat. Probe one byte past the limit.
package func readProposalBytes(_ input: FileHandle) throws -> Data {
    var data = Data()
    do {
        while let chunk = try input.read(upToCount: min(65536, proposalByteLimit + 1 - data.count)),
              !chunk.isEmpty {
            try checkProposalSize(data.count + chunk.count)
            data.append(chunk)
        }
    } catch let refusal as DraftRefusal {
        throw refusal
    } catch {
        throw ProposalReadError.unreadable
    }
    return data
}
