package middlewares

import (
	"net/http"
	"os"	
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwt_key []byte

func LoadJwtConfig() {
	jwt_key_aux := os.Getenv("JWT_SECRET_KEY")

	if jwt_key_aux == ""{
		panic("JWT_SECRET_KEY ou ADMIN_EMAIL não configurados")
	}

	jwt_key = []byte(jwt_key_aux)
}

func JWTAuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        tokenString, err := c.Cookie("access_token")
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "não autenticado"})
            c.Abort()
            return
        }

        token, err := jwt.ParseWithClaims(
            tokenString,
            &jwt.RegisteredClaims{},
            func(token *jwt.Token) (interface{}, error) {
                return jwt_key, nil
            },
        )

        if err != nil || !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
            c.Abort()
            return
        }

        claims := token.Claims.(*jwt.RegisteredClaims)

        c.Set("user_id", claims.Subject)
        c.Next()
    }
}