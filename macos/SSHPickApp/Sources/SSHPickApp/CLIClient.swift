import Foundation

struct CLIClient: Sendable {
    private let environment = ProcessInfo.processInfo.environment

    func listHosts() throws -> [HostRecord] {
        let data = try runSSHPick(arguments: arguments(base: ["hosts", "--json"]))
        let decoder = JSONDecoder()
        return try decoder.decode([HostRecord].self, from: data)
    }

    func launchInTerminal(alias: String) throws {
        _ = try runSSHPick(arguments: arguments(base: ["launch", "--terminal-app", alias]))
    }

    private func arguments(base: [String]) -> [String] {
        guard let configPath = environment["SSHPICK_CONFIG_PATH"], !configPath.isEmpty else {
            return base
        }

        return base + ["--config", configPath]
    }

    private func runSSHPick(arguments: [String]) throws -> Data {
        let executable = try resolveCLIPath()
        let result = try run(executable: executable, arguments: arguments)
        if result.status == 0 {
            return result.stdout
        }

        let message = String(decoding: result.stderr, as: UTF8.self).trimmingCharacters(in: .whitespacesAndNewlines)
        throw CLIError.commandFailed(message.isEmpty ? "sshpick exited with status \(result.status)" : message)
    }

    private func resolveCLIPath() throws -> String {
        if let path = environment["SSHPICK_CLI_PATH"], FileManager.default.isExecutableFile(atPath: path) {
            return path
        }

        let candidates = [
            "/opt/homebrew/bin/sshpick",
            "/usr/local/bin/sshpick",
        ]
        for candidate in candidates where FileManager.default.isExecutableFile(atPath: candidate) {
            return candidate
        }

        let whichResult = try run(executable: "/usr/bin/which", arguments: ["sshpick"])
        let candidate = String(decoding: whichResult.stdout, as: UTF8.self).trimmingCharacters(in: .whitespacesAndNewlines)
        if whichResult.status == 0, !candidate.isEmpty, FileManager.default.isExecutableFile(atPath: candidate) {
            return candidate
        }

        throw CLIError.cliNotFound
    }

    private func run(executable: String, arguments: [String]) throws -> ProcessResult {
        let process = Process()
        process.executableURL = URL(fileURLWithPath: executable)
        process.arguments = arguments

        let stdout = Pipe()
        let stderr = Pipe()
        process.standardOutput = stdout
        process.standardError = stderr

        try process.run()
        process.waitUntilExit()

        let stdoutData = stdout.fileHandleForReading.readDataToEndOfFile()
        let stderrData = stderr.fileHandleForReading.readDataToEndOfFile()

        return ProcessResult(stdout: stdoutData, stderr: stderrData, status: process.terminationStatus)
    }
}

private struct ProcessResult {
    let stdout: Data
    let stderr: Data
    let status: Int32
}

private enum CLIError: LocalizedError {
    case cliNotFound
    case commandFailed(String)

    var errorDescription: String? {
        switch self {
        case .cliNotFound:
            return "Unable to find the sshpick CLI. Install it first or set SSHPICK_CLI_PATH."
        case let .commandFailed(message):
            return message
        }
    }
}
