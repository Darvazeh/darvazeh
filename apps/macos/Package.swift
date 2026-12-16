// swift-tools-version:5.9
// The Darvazeh menu bar app. Build the whole .app with scripts/build.sh.
import PackageDescription

let package = Package(
    name: "Darvazeh",
    platforms: [.macOS(.v13)],
    targets: [
        .executableTarget(name: "Darvazeh", path: "Sources/Darvazeh"),
        .testTarget(name: "DarvazehTests", dependencies: ["Darvazeh"], path: "Tests/DarvazehTests"),
    ]
)
