package token_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"cool-practice/backend/internal/schemas"
	"cool-practice/backend/internal/service"
	"cool-practice/backend/internal/token"

	"github.com/golang-jwt/jwt/v5"
)

// Manager подходит под интерфейс, которого ждёт middleware Яна.
var _ service.TokenVerifier = (*token.Manager)(nil)

var (
	testSecret = []byte("0123456789abcdef0123456789abcdef")
	testUser   = schemas.TokenClaims{ID: 42, Username: "ivan", Privileges: 1, PasswordVersion: 2}
)

func TestIssueAndVerify(t *testing.T) {
	manager, err := token.New(testSecret)
	if err != nil {
		t.Fatal(err)
	}

	raw, err := manager.Issue(testUser)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		t.Fatalf("token has %d parts, want 3", len(parts))
	}
	if alg := decodeSegment(t, parts[0])["alg"]; alg != "HS256" {
		t.Errorf("alg = %v, want HS256", alg)
	}
	payload := decodeSegment(t, parts[1])
	for key, want := range map[string]float64{"id": 42, "privileges": 1, "password_version": 2} {
		if payload[key] != want {
			t.Errorf("claim %q = %v, want %v", key, payload[key], want)
		}
	}
	if payload["username"] != "ivan" {
		t.Errorf("claim username = %v, want ivan", payload["username"])
	}
	for _, forbidden := range []string{"password", "password_hash"} {
		if _, ok := payload[forbidden]; ok {
			t.Errorf("token must not contain %q", forbidden)
		}
	}
	expires, ok := payload["exp"].(float64)
	if !ok {
		t.Fatalf("token must contain exp, got %v", payload["exp"])
	}
	if remaining := time.Until(time.Unix(int64(expires), 0)); remaining < token.Lifetime-time.Minute || remaining > token.Lifetime+time.Minute {
		t.Errorf("token expires in %s, want %s", remaining, token.Lifetime)
	}
	if token.ExpiresIn != 21600 {
		t.Errorf("ExpiresIn = %d, want 21600", token.ExpiresIn)
	}

	// privileges = 0 — обычный пользователь; он проходит круг наравне с админом.
	for _, want := range []schemas.TokenClaims{testUser, {ID: 7, Username: "masha", PasswordVersion: 1}} {
		raw, err := manager.Issue(want)
		if err != nil {
			t.Fatal(err)
		}
		got, err := manager.Verify(context.Background(), raw)
		if err != nil {
			t.Fatalf("verify %q: %v", want.Username, err)
		}
		if got != want {
			t.Errorf("verified = %+v, want %+v", got, want)
		}
	}
}

func TestVerifyRejects(t *testing.T) {
	manager, err := token.New(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	anotherSecret := []byte("ffffffffffffffffffffffffffffffff")
	inAnHour := jwt.MapClaims{"exp": time.Now().Add(time.Hour).Unix()}

	valid, err := manager.Issue(testUser)
	if err != nil {
		t.Fatal(err)
	}
	other, err := manager.Issue(schemas.TokenClaims{ID: 7, Username: "masha", PasswordVersion: 1})
	if err != nil {
		t.Fatal(err)
	}
	validParts, otherParts := strings.Split(valid, "."), strings.Split(other, ".")

	tests := []struct {
		name string
		raw  string
	}{
		{"another secret", sign(t, jwt.SigningMethodHS256, anotherSecret, inAnHour)},
		{"expired", sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"exp": time.Now().Add(-time.Minute).Unix()})},
		{"no expiration", sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{})},
		{"another algorithm", sign(t, jwt.SigningMethodHS384, testSecret, inAnHour)},
		{"unsigned", sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, inAnHour)},
		{"tampered payload", validParts[0] + "." + otherParts[1] + "." + validParts[2]},
		{"not a token", "not-a-token"},
		{"empty", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := manager.Verify(context.Background(), tt.raw)
			if err == nil || got != (schemas.TokenClaims{}) {
				t.Errorf("token accepted: claims %+v, err %v", got, err)
			}
		})
	}
}

func TestNewRejectsWeakSecret(t *testing.T) {
	for _, secret := range [][]byte{nil, []byte("short"), testSecret[:31]} {
		if _, err := token.New(secret); err == nil {
			t.Errorf("secret of %d bytes was accepted", len(secret))
		}
	}
}

// sign подписывает claims указанным способом — так готовятся плохие токены.
func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()

	raw, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// decodeSegment разбирает часть токена так же, как тесты API Яна.
func decodeSegment(t *testing.T, segment string) map[string]any {
	t.Helper()

	data, err := base64.RawURLEncoding.DecodeString(segment)
	if err != nil {
		t.Fatal(err)
	}
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	return value
}
