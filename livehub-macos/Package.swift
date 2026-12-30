// swift-tools-version:5.9
import PackageDescription

let package = Package(
    name: "LiveHubMac",
    platforms: [
        .macOS(.v13)
    ],
    products: [
        .executable(name: "LiveHubMac", targets: ["LiveHubMac"])
    ],
    dependencies: [
        // 4.118+ requires the Swift 6 toolchain; keep the Swift 5.9 floor
        // documented in the README working.
        .package(url: "https://github.com/vapor/vapor.git", "4.92.0"..<"4.118.0")
    ],
    targets: [
        .executableTarget(
            name: "LiveHubMac",
            dependencies: [
                .product(name: "Vapor", package: "vapor")
            ],
            path: "Sources/LiveHubMac"
        ),
        .testTarget(
            name: "LiveHubMacTests",
            dependencies: [
                .target(name: "LiveHubMac")
            ],
            path: "Tests/LiveHubMacTests"
        )
    ]
)
