// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "SSHPickApp",
    platforms: [
        .macOS(.v13),
    ],
    products: [
        .executable(name: "SSHPickApp", targets: ["SSHPickApp"]),
    ],
    targets: [
        .executableTarget(
            name: "SSHPickApp",
            path: "Sources/SSHPickApp"
        ),
    ]
)
