package util

import (
	"regexp"
	"sqas/package/log"
	"strings"
)

func IsValidPhoneNumber(number string) bool {
	// Define the regular expression pattern for a 10-digit number starting with '0'
	pattern := `^[0]\d{9}$`

	// Create a regular expression object
	regex := regexp.MustCompile(pattern)

	// Check if the number matches the pattern
	return regex.MatchString(number)
}

func IsValidTzPhoneNumber(number string) bool {
	// Pattern: must start with 255 and then 9 digits
	pattern := `^255\d{9}$`
	// Compile the regex
	regex := regexp.MustCompile(pattern)

	// Check for match
	return regex.MatchString(number)
}

func CleanAndValidatePhone(input string) (string, bool) {
	// Use regex to remove all non-digit characters
	re := regexp.MustCompile(`\D`)
	cleaned := re.ReplaceAllString(input, "")

	// Check if cleaned string has exactly 12 digits
	if len(cleaned) != 12 {
		return "", false
	}

	return cleaned, true
}

func ExtractLocalPhone(fullPhone string) string {
	// Remove all non-digit characters (e.g., "(", ")", "-", spaces)
	re := regexp.MustCompile(`\D`)
	cleaned := re.ReplaceAllString(fullPhone, "")

	// Ensure it starts with '255' and has exactly 12 digits
	if len(cleaned) != 12 || !strings.HasPrefix(cleaned, "255") {
		log.Error("invalid phone number: must be 12 digits and start with '255'")
		return ""
	}

	// Return only the last 9 digits
	return cleaned[3:]
}
