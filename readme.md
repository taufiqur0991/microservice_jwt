# 🔐 JWT Authentication Service (Single Token)

Auth Service berbasis **Golang + gRPC** dengan **RSA JWT (RS256)** dan contoh implementasi **Fastify (Node.js)** sebagai client menggunakan **gRPC Introspection**.

> ✅ **Single Token Architecture** (tanpa refresh token)
>
> Token diverifikasi **terpusat** oleh auth-service melalui gRPC, bukan diverifikasi lokal di masing-masing service.

---

## 🧱 Arsitektur

```
Client (HTTP / WS)
   │
   ▼
Fastify Service (API / Chat / WS)
   │  gRPC Introspect
   ▼
Auth Service (Golang)
```

### Kenapa model ini?
- 🔐 Public/Private key **tidak tersebar**
- 🧠 Centralized auth logic
- 🚫 Bisa revoke token kapan saja
- 📈 Cocok untuk microservice & scaling

---

## ✨ Fitur Utama

- RSA JWT (**RS256**)
- Auto-generate RSA key saat startup
- Single token (tanpa refresh token)
- HTTP login/register
- gRPC `Introspect()` untuk validasi token
- Fastify middleware via gRPC

---

## 📁 Struktur Project

```
auth-service/
├── auth/
│   ├── jwt.go
│   ├── rsa.go
│   └── key_manager.go
├── http/
│   └── auth_http.go
├── service/
│   └── auth_grpc.go
├── pb/
│   └── auth.pb.go
├── proto/
│   └── auth.proto
├── keys/
│   ├── jwt_private.pem
│   └── jwt_public.pem
├── main.go
└── README.md
```

---

## 🔑 RSA Key Management

Key akan **dibuat otomatis** saat service pertama kali dijalankan.

```go
auth.EnsureRSAKeys(
  "keys/jwt_private.pem",
  "keys/jwt_public.pem",
)

auth.LoadKeys(
  "keys/jwt_private.pem",
  "keys/jwt_public.pem",
)
```

- Private key hanya digunakan di auth-service
- Service lain **TIDAK perlu public key**

---

## 🚀 Menjalankan Auth Service

```bash
go mod tidy
go run main.go
```

Service akan berjalan di:
- HTTP  : `:3000`
- gRPC  : `:50051`

---

## 🔐 Login (HTTP)

```http
POST /login
Content-Type: application/json

{
  "email": "test@mail.com",
  "password": "123456"
}
```

### Response
```json
{
  "token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

---

## 🔎 gRPC Introspection (Core Concept)

```proto
service AuthService {
  rpc Introspect (TokenRequest) returns (TokenResponse);
}

message TokenRequest {
  string token = 1;
}

message TokenResponse {
  bool active = 1;
  uint64 user_id = 2;
  string username = 3;
}
```

Fastify **tidak memverifikasi JWT**, hanya menanyakan:
> "Token ini valid atau tidak?"

---

## 🌐 Fastify gRPC Client

### Install dependency

```bash
npm install
```

### gRPC Client

```js
const client = new proto.AuthService(
  "localhost:50051",
  grpc.credentials.createInsecure()
);
```

---

## 🛡️ JWT Middleware (Fastify)

```js
async function authMiddleware(request, reply) {
  const token = request.headers.authorization?.replace("Bearer ", "");

  if (!token) return reply.code(401).send({ error: "No token" });

  return new Promise((resolve, reject) => {
    authClient.Introspect({ token }, (err, res) => {
      if (err || !res.active) {
        reply.code(401).send({ error: "Invalid token" });
        return reject();
      }

      request.user = {
        id: res.user_id,
        username: res.username,
      };

      resolve();
    });
  });
}
```

---

## 🔒 Protected Route (Fastify)

```js
fastify.get(
  "/protected",
  { preHandler: authMiddleware },
  async (request) => {
    return {
      message: "OK",
      user: request.user,
    };
  }
);
```

---

## 🧪 Testing

### 1️⃣ Login

```bash
curl -X POST http://localhost:3000/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@mail.com","password":"123456"}'
```

### 2️⃣ Access Protected Route

```bash
curl http://localhost:4000/protected \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

## ⚠️ Kenapa Tidak Pakai Refresh Token?

Project ini **sengaja single token**:

- Cocok internal service / enterprise
- Token lifetime pendek
- Bisa revoke via database / cache
- Simpler & safer untuk microservice

> Refresh token bisa ditambahkan di layer auth-service bila dibutuhkan.

---

## 📌 Roadmap (Optional)

- Redis cache introspection
- Token revoke list
- WebSocket auth handshake
- Docker Compose
- Rate limit per user

---

Built with ❤️ using **Golang, gRPC, RSA JWT, Fastify**

---

## 📜 License

MIT

