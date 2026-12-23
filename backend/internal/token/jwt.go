// Package token выпускает JWT и проверяет их подпись, алгоритм и срок действия.
package token

import (
	"context"
	"errors"
	"time"

	"cool-practice/backend/internal/schemas"

	"github.com/golang-jwt/jwt/v5"
)

// Lifetime — срок жизни токена из контракта; ExpiresIn — он же в секундах
// для поля expires_in ответа login.
const (
	Lifetime  = 6 * time.Hour
	ExpiresIn = int(Lifetime / time.Second)
)

// minSecretBytes — ключ HS256 короче считается слабым.
const minSecretBytes = 32

var ErrWeakSecret = errors.New("jwt secret must be at least 32 bytes")

// Manager выпускает и проверяет токены алгоритмом HS256.
type Manager struct {
	secret []byte
}

// New создаёт менеджер с ключом подписи не короче 32 байт.
func New(secret []byte) (*Manager, error) {
	if len(secret) < minSecretBytes {
		return nil, ErrWeakSecret
	}
	return &Manager{secret: secret}, nil
}

// claims — данные пользователя и стандартные поля токена (exp, iat).
type claims struct {
	schemas.TokenClaims
	jwt.RegisteredClaims
}

// Issue подписывает данные пользователя. Их берут из БД, а не из запроса.
func (m *Manager) Issue(user schemas.TokenClaims) (string, error) {
	now := time.Now()
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		TokenClaims: user,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(Lifetime)),
		},
	})
	return t.SignedString(m.secret)
}

// Verify реализует service.TokenVerifier: данные возвращаются только для токена
// с верной подписью HS256 и непрошедшим сроком exp.
func (m *Manager) Verify(_ context.Context, raw string) (schemas.TokenClaims, error) {
	parsed, err := jwt.ParseWithClaims(raw, &claims{}, func(*jwt.Token) (any, error) {
		return m.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil {
		return schemas.TokenClaims{}, err
	}
	return parsed.Claims.(*claims).TokenClaims, nil
}
