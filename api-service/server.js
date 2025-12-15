const fastify = require("fastify")();
const authMiddleware = require("./middleware/auth");

fastify.get(
  "/protected",
  { preHandler: authMiddleware },
  async (request, reply) => {
    return {
      message: "OK",
      user: request.user,
    };
  }
);

fastify.listen({ port: 4000 });
