package external

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"knowledge-base/domain/user"
)

type TokenGeneratorImpl struct{}

func NewTokenGeneratorImpl() *TokenGeneratorImpl {
	return &TokenGeneratorImpl{}
}

func (t *TokenGeneratorImpl) Generate(userID user.UserId) (string, error) {
	godotenv.Load()
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "default-secret-key-change-in-production"
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID.Value(),
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})

	return token.SignedString([]byte(secret))
}
