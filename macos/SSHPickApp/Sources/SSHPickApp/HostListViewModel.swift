import Foundation

struct HostRecord: Decodable, Identifiable {
    let alias: String
    let hostName: String
    let user: String
    let port: String
    let identityFile: String
    let proxyJump: String
    let sourcePath: String

    var id: String { alias }

    var subtitle: String {
        var parts: [String] = []

        if !hostName.isEmpty {
            if !user.isEmpty {
                parts.append("\(user)@\(hostName)")
            } else {
                parts.append(hostName)
            }
        } else if !user.isEmpty {
            parts.append("user \(user)")
        }

        if !port.isEmpty {
            parts.append("port \(port)")
        }

        return parts.joined(separator: " | ")
    }
}

@MainActor
final class HostListViewModel: ObservableObject {
    @Published var hosts: [HostRecord] = []
    @Published var searchText = ""
    @Published var errorMessage: String?
    @Published var isLoading = false

    private let client = CLIClient()

    var filteredHosts: [HostRecord] {
        let query = searchText.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        guard !query.isEmpty else {
            return hosts
        }

        return hosts.filter { host in
            let haystack = [
                host.alias,
                host.hostName,
                host.user,
                host.port,
                host.identityFile,
                host.proxyJump,
                host.sourcePath,
            ]
            .joined(separator: " ")
            .lowercased()

            return haystack.contains(query)
        }
    }

    func loadHosts() {
        isLoading = true
        errorMessage = nil
        let client = self.client

        Task {
            do {
                let hosts = try await Task.detached(priority: .userInitiated) {
                    try client.listHosts()
                }.value
                self.hosts = hosts
            } catch {
                self.errorMessage = error.localizedDescription
            }

            self.isLoading = false
        }
    }

    func launch(_ host: HostRecord) {
        errorMessage = nil
        let client = self.client
        let alias = host.alias

        Task {
            do {
                try await Task.detached(priority: .userInitiated) {
                    try client.launchInTerminal(alias: alias)
                }.value
                self.loadHosts()
            } catch {
                self.errorMessage = error.localizedDescription
            }
        }
    }
}
