package utils

import (
	"cntfrtend/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userid uint,name string, email string) (string, string, error) {
	accessClaims := jwt.MapClaims{
		"user_id":userid,
		"user_name":name,
		"user_email":email,
		"exp":time.Now().Add(10 * time.Minute).Unix(),
	}

	refreshClaims:=jwt.MapClaims{
		"user_email":email,
		"exp":time.Now().Add(7 * 24 * time.Hour).Unix(),
	}

	AccessToken,err := jwt.NewWithClaims(jwt.SigningMethodHS256,accessClaims).
	SignedString([]byte(config.GetEnv("JWT_ACCESS","access")))

	if err != nil {
		return "","",err
	}

	RefreshToken,err := jwt.NewWithClaims(jwt.SigningMethodHS256,refreshClaims).
	SignedString([]byte(config.GetEnv("JWT_REFRESH","refresh")))

	if err != nil {
		
		return "","",err
	}

	return AccessToken,RefreshToken,nil
}