import Vapor

/// Requires `Authorization: Bearer <LIVEHUB_AUTH_TOKEN>` on every /api route.
struct BearerAuthMiddleware: AsyncMiddleware {
    let token: String

    func respond(to request: Request, chainingTo next: AsyncResponder) async throws -> Response {
        guard let authorization = request.headers.bearerAuthorization,
              constantTimeEquals(authorization.token, token) else {
            throw Abort(.unauthorized, reason: "missing or invalid bearer token")
        }
        return try await next.respond(to: request)
    }
}

private func constantTimeEquals(_ lhs: String, _ rhs: String) -> Bool {
    let left = Array(lhs.utf8)
    let right = Array(rhs.utf8)
    let length = max(left.count, right.count)
    var difference: UInt8 = left.count == right.count ? 0 : 1

    for index in 0..<length {
        let l = index < left.count ? left[index] : 0
        let r = index < right.count ? right[index] : 0
        difference |= l ^ r
    }
    return difference == 0
}
