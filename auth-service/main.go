package main

import (
	"log"
	"net"

	"auth-service/auth"
	"auth-service/config"
	"auth-service/database"
	"auth-service/http"
	"auth-service/models"
	"auth-service/pb"
	"auth-service/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {

	// 1️⃣ load ENV dulu
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file loaded")
	}

	// 2️⃣ generate RSA key kalau belum ada
	if err := auth.EnsureRSAKeys(
		"keys/jwt_private.pem",
		"keys/jwt_public.pem",
	); err != nil {
		panic(err)
	}

	// 3️⃣ load RSA key ke memory (SATU-SATUNYA SOURCE)
	if err := auth.LoadKeys(
		"keys/jwt_private.pem",
		"keys/jwt_public.pem",
	); err != nil {
		panic(err)
	}

	// 4️⃣ load config
	cfg := config.Load()
	if cfg.DB_DSN == "" {
		panic("DB_DSN is empty")
	}

	// 5️⃣ connect DB
	db, err := database.Connect(cfg.DB_DSN)
	if err != nil {
		panic(err)
	}

	db.AutoMigrate(&models.User{})

	// HTTP SERVER
	go func() {
		r := gin.Default()
		http.Register(r, db)
		r.Run(":3000")
	}()

	// gRPC SERVER
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		panic(err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterAuthServiceServer(grpcServer, &service.AuthGRPC{DB: db})

	log.Println("Auth HTTP :3000 | gRPC :50051")
	grpcServer.Serve(lis)
}
