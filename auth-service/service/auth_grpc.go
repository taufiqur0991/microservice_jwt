package service

import (
	"context"

	"auth-service/auth"
	"auth-service/models"
	"auth-service/pb"

	"gorm.io/gorm"
)

type AuthGRPC struct {
	pb.UnimplementedAuthServiceServer
	DB *gorm.DB
}

func (a *AuthGRPC) Introspect(ctx context.Context, req *pb.TokenRequest) (*pb.TokenResponse, error) {
	claims, err := auth.Verify(req.Token)
	if err != nil {
		return &pb.TokenResponse{Active: false}, nil
	}

	userID := uint(claims["sub"].(float64))
	jti := claims["jti"].(string)

	var user models.User
	a.DB.First(&user, userID)

	if user.ActiveTokenID != jti {
		return &pb.TokenResponse{Active: false}, nil
	}

	return &pb.TokenResponse{
		Active:   true,
		UserId:   uint64(user.ID),
		Username: user.Username,
	}, nil
}
