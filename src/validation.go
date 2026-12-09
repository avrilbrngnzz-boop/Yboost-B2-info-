package yboost

import (
	"regexp"
	"strings"
)

var (
	allowedPasswordCharacters = regexp.MustCompile(`^[\x21-\x7E]+$`)
	passwordHasUpper          = regexp.MustCompile(`[A-Z]`)
	passwordHasLower          = regexp.MustCompile(`[a-z]`)
	passwordHasDigit          = regexp.MustCompile(`[0-9]`)
	passwordHasSpecial        = regexp.MustCompile(`[!"#$%&'()*+,\-./:;<=>?@[\\\]^_{|}~]`)
	emailPattern              = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
)

const invalidUsernameCharacters = "!\"#$%&'()*+,-./:;<=>?@[\\]^ ` {|}~€£¥©®™§"

func isValidUsername(username string) bool {
	for _, character := range username {
		if strings.ContainsRune(invalidUsernameCharacters, character) {
			return false
		}
	}
	return true
}

func isValidEmail(email string) bool {
	return emailPattern.MatchString(email)
}

func isValidPassword(password string, minimumLength int) bool {
	return len(password) >= minimumLength &&
		allowedPasswordCharacters.MatchString(password) &&
		passwordHasUpper.MatchString(password) &&
		passwordHasLower.MatchString(password) &&
		passwordHasDigit.MatchString(password) &&
		passwordHasSpecial.MatchString(password)
}
