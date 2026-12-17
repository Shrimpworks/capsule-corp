// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Capsule",
    platforms: [.macOS(.v14)],
    products: [
        .executable(name: "capsule", targets: ["capsule"]),
        .library(name: "CapsuleDraftCore", targets: ["CapsuleDraftCore"]),
        .executable(name: "CapsuleApp", targets: ["CapsuleApp"]),
    ],
    targets: [
        .executableTarget(name: "capsule", dependencies: ["CapsuleDraftCore"]),
        .testTarget(name: "CapsuleCLITests", dependencies: ["capsule", "CapsuleDraftCore", "CapsuleApp"]),
        .target(name: "CapsuleDraftCore"),
        .executableTarget(name: "CapsuleApp", dependencies: ["CapsuleDraftCore"]),
        .testTarget(name: "CapsuleAppTests", dependencies: ["CapsuleApp", "CapsuleDraftCore"]),
        .testTarget(name: "CapsuleDraftCoreTests", dependencies: ["CapsuleDraftCore"]),
    ]
)
