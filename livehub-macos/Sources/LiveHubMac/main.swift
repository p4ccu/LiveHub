import Darwin
import Foundation
import Vapor

var environment = try Environment.detect()
try LoggingSystem.bootstrap(from: &environment)

let application = Application(environment)

do {
    let configuration = try AppConfig.load()
    try configure(application, config: configuration)
    try application.run()
} catch {
    application.logger.report(error: error)
    application.shutdown()
    exit(1)
}

application.shutdown()
