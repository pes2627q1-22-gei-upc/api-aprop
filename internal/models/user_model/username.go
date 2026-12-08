package user_model

import (
	"regexp"
	"strings"
)

// UsernamePattern is the shared username rule (registration, auth sync and profile update).
// A username has 3 to 30 characters, uses only ASCII letters, digits, underscore, hyphen and
// dot, and starts and ends with a letter or digit. {1,28} is the characters between those
// two ends, so the whole string is 3 to 30 characters.
//
// Consecutive dots ("..") also match this pattern. ValidUsername rejects them: Go's RE2
// engine has no lookahead.
var UsernamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{1,28}[a-zA-Z0-9]$`)

// UsernameRule is the human-readable form of UsernamePattern plus the ban on consecutive dots.
const UsernameRule = "must be 3-30 characters, start and end with a letter or digit, and contain only letters, digits, underscores, hyphens and dots without consecutive dots"

// ValidUsername reports whether username follows UsernamePattern and contains no consecutive dots.
// Surrounding space is not trimmed here.
func ValidUsername(username string) bool {
	return UsernamePattern.MatchString(username) && !strings.Contains(username, "..")
}
