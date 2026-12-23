package validation_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"cool-practice/backend/internal/validation"
)

func TestLimits(t *testing.T) {
	tests := []struct {
		name    string
		check   func(string) error
		valid   []string
		invalid []string
		wantErr string
	}{
		{
			name:    "username",
			check:   validation.Username,
			valid:   []string{"abc", strings.Repeat("a", 32), strings.Repeat("я", 32)},
			invalid: []string{"", "ab", strings.Repeat("я", 33)},
			wantErr: "username must be 3-32 characters",
		},
		{
			name:    "password",
			check:   validation.Password,
			valid:   []string{"12345678", strings.Repeat("a", 72), strings.Repeat("я", 36)},
			invalid: []string{"", "1234567", strings.Repeat("a", 73), strings.Repeat("я", 37)},
			wantErr: "password must be 8-72 bytes",
		},
		{
			name:  "email",
			check: validation.Email,
			valid: []string{
				"ivan@example.com",
				strings.Repeat("a", 242) + "@example.com",
				strings.Repeat("я", 126) + "@пример.рф", // 136 символов, 270 байт
			},
			invalid: []string{
				"",
				"not-an-email",
				"Ivan <ivan@example.com>",
				strings.Repeat("a", 243) + "@example.com",
				strings.Repeat("x", 243) + "@example.com",
			},
			wantErr: "invalid email",
		},
		{
			name:    "message text",
			check:   validation.MessageText,
			valid:   []string{"привет!", strings.Repeat("я", 4000)},
			invalid: []string{"", strings.Repeat("я", 4001)},
			wantErr: "text must be 1-4000 characters",
		},
		{
			name:    "chat title",
			check:   validation.ChatTitle,
			valid:   []string{"a", strings.Repeat("я", 64)},
			invalid: []string{"", strings.Repeat("я", 65)},
			wantErr: "title must be 1-64 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, value := range tt.valid {
				if err := tt.check(value); err != nil {
					t.Errorf("%d bytes, %d characters: rejected with %q", len(value), utf8.RuneCountInString(value), err)
				}
			}
			for _, value := range tt.invalid {
				if err := tt.check(value); err == nil || err.Error() != tt.wantErr {
					t.Errorf("%d bytes, %d characters: error = %v, want %q", len(value), utf8.RuneCountInString(value), err, tt.wantErr)
				}
			}
		})
	}
}
