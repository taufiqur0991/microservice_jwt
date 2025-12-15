package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"auth-service/auth"
	"auth-service/models"
)

func Register(r *gin.Engine, db *gorm.DB) {

	// REGISTER
	r.POST("/register", func(c *gin.Context) {
		var req struct {
			Email    string
			Password string
			Username string
		}
		if c.ShouldBindJSON(&req) != nil {
			c.JSON(400, gin.H{"error": "invalid"})
			return
		}

		hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 12)

		user := models.User{
			Email:        req.Email,
			PasswordHash: string(hash),
			Username:     req.Username,
		}
		db.Create(&user)

		c.JSON(200, gin.H{"status": "registered"})
	})

	// LOGIN
	r.POST("/login", func(c *gin.Context) {
		var req struct {
			Email    string
			Password string
		}
		c.ShouldBindJSON(&req)

		var user models.User
		if db.Where("email = ?", req.Email).First(&user).Error != nil {
			c.JSON(401, gin.H{"error": "invalid"})
			return
		}

		if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
			c.JSON(401, gin.H{"error": "invalid"})
			return
		}

		jti := uuid.NewString()
		user.ActiveTokenID = jti
		db.Save(&user)

		token, _ := auth.Generate(user.ID, user.Username, jti)
		c.JSON(200, gin.H{"token": token})
	})
}
