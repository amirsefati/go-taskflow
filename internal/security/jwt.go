package security

import (
	"strconv"
	"time"

	"taskflow/internal/apperror"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
	secret   []byte
	duration time.Duration
}

func NewJWTManager(
	secret string,
	duration time.Duration,
) *JWTManager {
	return &JWTManager{
		secret:   []byte(secret),
		duration: duration,
	}
}

func (m *JWTManager) Generate(
	userID uint,
) (string, error) {
	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject: strconv.FormatUint(
			uint64(userID), 10,
		),

		Issuer: "taskflow",

		Audience: jwt.ClaimStrings{
			"taskflow-api",
		},

		IssuedAt: jwt.NewNumericDate(now),

		ExpiresAt: jwt.NewNumericDate(
			now.Add(m.duration),
		),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(m.secret)
}

func (m *JWTManager) Verify(
	tokenString string,
) (uint, error) {
	claims := &jwt.RegisteredClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,

		func(token *jwt.Token) (any, error) {
			return m.secret, nil
		},

		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer("taskflow"),
		jwt.WithAudience("taskflow-api"),
		jwt.WithExpirationRequired(),
	)

	if err != nil || !token.Valid {
		return 0, apperror.ErrUnauthorized
	}

	userID, err := strconv.ParseUint(
		claims.Subject,
		10,
		strconv.IntSize,
	)

	if err != nil || userID == 0 {
		return 0, apperror.ErrUnauthorized
	}

	return uint(userID), nil
}

func (m *JWTManager) ExpiresIn() int {
	return int(m.duration.Seconds())
}
