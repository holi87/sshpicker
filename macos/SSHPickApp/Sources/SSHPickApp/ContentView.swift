import SwiftUI

struct ContentView: View {
    @ObservedObject var model: HostListViewModel

    var body: some View {
        VStack(spacing: 0) {
            header
            Divider()
            content
        }
        .background(Color(nsColor: .windowBackgroundColor))
    }

    private var header: some View {
        HStack(alignment: .center, spacing: 12) {
            VStack(alignment: .leading, spacing: 4) {
                Text("SSHPick")
                    .font(.title2.weight(.semibold))
                Text("Clickable SSH aliases powered by the CLI core")
                    .font(.subheadline)
                    .foregroundStyle(.secondary)
            }

            Spacer()

            Button("Reload") {
                model.loadHosts()
            }
            .keyboardShortcut("r", modifiers: [.command])
            .disabled(model.isLoading)
        }
        .padding(20)
    }

    @ViewBuilder
    private var content: some View {
        VStack(spacing: 12) {
            TextField("Filter hosts", text: $model.searchText)
                .textFieldStyle(.roundedBorder)
                .padding(.horizontal, 20)
                .padding(.top, 16)

            if let errorMessage = model.errorMessage {
                Text(errorMessage)
                    .foregroundStyle(.red)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, 20)
            }

            if model.isLoading {
                VStack {
                    Spacer()
                    ProgressView("Loading SSH hosts…")
                    Spacer()
                }
            } else if model.filteredHosts.isEmpty {
                VStack(spacing: 8) {
                    Spacer()
                    Text("No hosts found")
                        .font(.headline)
                    Text("Check your SSH config or current filter.")
                        .foregroundStyle(.secondary)
                    Spacer()
                }
            } else {
                List(model.filteredHosts) { host in
                    Button {
                        model.launch(host)
                    } label: {
                        HostRow(host: host)
                    }
                    .buttonStyle(.plain)
                }
                .listStyle(.inset)
            }
        }
    }
}

private struct HostRow: View {
    let host: HostRecord

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(host.alias)
                .font(.headline)

            if !host.subtitle.isEmpty {
                Text(host.subtitle)
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }
        }
        .padding(.vertical, 4)
    }
}
