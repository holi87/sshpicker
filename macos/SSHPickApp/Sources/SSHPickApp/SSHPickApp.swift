import SwiftUI

@main
struct SSHPickApp: App {
    @StateObject private var model = HostListViewModel()

    var body: some Scene {
        WindowGroup("SSHPick") {
            ContentView(model: model)
                .frame(minWidth: 520, minHeight: 640)
                .task {
                    model.loadHosts()
                }
        }
        .windowResizability(.contentSize)
    }
}
