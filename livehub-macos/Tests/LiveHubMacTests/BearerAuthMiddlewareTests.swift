import Testing
import Vapor
@testable import LiveHubMac

@Suite("BearerAuthMiddleware")
struct BearerAuthMiddlewareTests {
    private func request(_ app: Application, headers: HTTPHeaders) -> Request {
        Request(
            application: app,
            method: .GET,
            url: URI(path: "/api/v1/ping"),
            headers: headers,
            on: app.eventLoopGroup.next()
        )
    }

    private func responseStatus(
        middleware: BearerAuthMiddleware,
        request: Request,
        responder: AsyncBasicResponder
    ) async -> HTTPResponseStatus? {
        do {
            return try await middleware.respond(to: request, chainingTo: responder).status
        } catch let abort as Abort {
            return abort.status
        } catch {
            return nil
        }
    }

    @Test func missingWrongAndValidTokens() async throws {
        let app = try await Application.make(.testing)
        let middleware = BearerAuthMiddleware(token: "secret-token")
        let responder = AsyncBasicResponder { _ in
            Response(status: .ok, body: .init(string: "pong"))
        }

        #expect(
            await responseStatus(
                middleware: middleware,
                request: request(app, headers: [:]),
                responder: responder
            ) == .unauthorized
        )
        #expect(
            await responseStatus(
                middleware: middleware,
                request: request(app, headers: ["Authorization": "Bearer wrong-token"]),
                responder: responder
            ) == .unauthorized
        )
        let valid = try await middleware.respond(
            to: request(app, headers: ["Authorization": "Bearer secret-token"]),
            chainingTo: responder
        )
        #expect(valid.status == .ok)
        #expect(valid.body.string == "pong")

        try await app.asyncShutdown()
    }
}
