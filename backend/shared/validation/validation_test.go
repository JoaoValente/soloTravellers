package validation

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestMessage(t *testing.T) {
	type req struct {
		Email       string `validate:"required,email"`
		NewPassword string `validate:"min=8"`
		Guests      int    `validate:"max=10"`
	}
	v := validator.New()

	tests := []struct {
		in   req
		want string
	}{
		{req{NewPassword: "longenough"}, "email is required"},
		{req{Email: "nope", NewPassword: "longenough"}, "email must be a valid email address"},
		{req{Email: "a@b.co", NewPassword: "short"}, "new password must be at least 8 characters"},
		{req{Email: "a@b.co", NewPassword: "longenough", Guests: 11}, "guests must be at most 10"},
	}
	for _, tt := range tests {
		if got := Message(v.Struct(tt.in)); got != tt.want {
			t.Errorf("Message() = %q, want %q", got, tt.want)
		}
	}

	if got := Message(errors.New("EOF")); got != "request body is required" {
		t.Errorf("EOF: got %q", got)
	}
}
