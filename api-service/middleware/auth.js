const authClient = require("../grpc/authClient");

async function authMiddleware(request, reply) {
  const header = request.headers.authorization;
  if (!header) {
    return reply.code(401).send({ error: "No token" });
  }

  const token = header.replace("Bearer ", "");

  return new Promise((resolve, reject) => {
    authClient.Introspect({ token }, (err, res) => {
      if (err || !res.active) {
        reply.code(401).send({ error: "Invalid token" });
        return reject();
      }

      // inject user context
      request.user = {
        id: res.user_id,
        username: res.username,
      };

      resolve();
    });
  });
}

module.exports = authMiddleware;
