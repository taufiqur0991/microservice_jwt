const grpc = require("@grpc/grpc-js");
const protoLoader = require("@grpc/proto-loader");
const path = require("path");

const packageDef = protoLoader.loadSync(
  path.join(__dirname, "../proto/auth.proto"),
  {
    keepCase: true,
    longs: String,
    defaults: true,
    oneofs: true,
  }
);

const proto = grpc.loadPackageDefinition(packageDef).auth;

const client = new proto.AuthService(
  "localhost:50051",
  grpc.credentials.createInsecure()
);

module.exports = client;
