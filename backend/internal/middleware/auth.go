package middleware

import (
	"net/http"
	"strings"
	"time"

	"recrutamento-backend/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthMiddleware struct {
	secret string
	cookieName string
}

func NewAuthMiddleware(env config.Env) AuthMiddleware {
	return AuthMiddleware{secret: env.JWTSecret, cookieName: env.CookieName}
}

func (m AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenString := ""

		authorization := ctx.GetHeader("Authorization")
		if authorization != "" {
			parts := strings.SplitN(authorization, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "formato de token inválido"})
				return
			}

			tokenString = parts[1]
		} else if cookieValue, err := ctx.Cookie(m.cookieName); err == nil {
			tokenString = cookieValue
		}

		if tokenString == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token não informado"})
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenSignatureInvalid
			}
			return []byte(m.secret), nil
		})
		if err != nil || !token.Valid {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "claims inválidos"})
			return
		}

		expiresAt, ok := claims["exp"].(float64)
		if !ok || time.Now().Unix() > int64(expiresAt) {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token expirado"})
			return
		}

		userID, ok := claims["sub"].(float64)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "usuário inválido"})
			return
		}

		ctx.Set("userID", uint(userID))
		ctx.Next()
	}
}