package auth

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MinPasswordLength is deliberately stricter than the API's original
	// placeholder: at least 12 characters, one letter and one digit.
	MinPasswordLength    = 12
	MaxPasswordLength    = 128
	MaxDisplayNameLength = 100
	MaxEmailLength       = 254
)

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateEmail(email string) string {
	if email == "" {
		return "email is required"
	}
	if len(email) > MaxEmailLength {
		return fmt.Sprintf("email must be at most %d characters", MaxEmailLength)
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "email must be a valid address"
	}
	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 {
		return "email must be a valid address"
	}
	return ""
}

func validatePassword(password string) string {
	length := utf8.RuneCountInString(password)
	if length < MinPasswordLength {
		return fmt.Sprintf("password must be at least %d characters", MinPasswordLength)
	}
	if length > MaxPasswordLength {
		return fmt.Sprintf("password must be at most %d characters", MaxPasswordLength)
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return "password must contain at least one letter and one digit"
	}
	return ""
}

func validateDisplayName(name string) string {
	length := utf8.RuneCountInString(strings.TrimSpace(name))
	if length == 0 {
		return "display_name is required"
	}
	if length > MaxDisplayNameLength {
		return fmt.Sprintf("display_name must be at most %d characters", MaxDisplayNameLength)
	}
	return ""
}

func validateRegister(in registerRequest) map[string]string {
	details := map[string]string{}
	if msg := validateEmail(in.Email); msg != "" {
		details["email"] = msg
	}
	if msg := validatePassword(in.Password); msg != "" {
		details["password"] = msg
	}
	if msg := validateDisplayName(in.DisplayName); msg != "" {
		details["display_name"] = msg
	}
	return details
}

func validateLogin(in loginRequest) map[string]string {
	details := map[string]string{}
	if msg := validateEmail(in.Email); msg != "" {
		details["email"] = msg
	}
	if in.Password == "" {
		details["password"] = "password is required"
	} else if utf8.RuneCountInString(in.Password) > MaxPasswordLength {
		details["password"] = fmt.Sprintf("password must be at most %d characters", MaxPasswordLength)
	}
	return details
}
