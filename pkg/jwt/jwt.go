package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Tipe token — mencegah token dipakai di luar tujuannya.
const (
	TypeAccess = "access"
)

type Claims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	Type   string `json:"type"`
	jwt.RegisteredClaims
}

type TokenInput struct {
	UserID string
	Role   string
	Type   string
	TTL    time.Duration
}

// GenerateToken membuat JWT baru dan mengembalikan token string beserta jti
// (ID unik token, berguna bila nanti ingin menambah mekanisme blacklist).
func GenerateToken(secret string, in TokenInput) (token string, jti string, err error) {
	jti = uuid.NewString()
	claims := Claims{
		UserID: in.UserID,
		Role:   in.Role,
		Type:   in.Type,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(in.TTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err = t.SignedString([]byte(secret))
	return token, jti, err
}

// ParseToken memverifikasi & mem-parsing JWT.
func ParseToken(secret, tokenStr string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired token")
	}
	return claims, nil
}
