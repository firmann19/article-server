package utils

import (
	"regexp"
	"strings"
)

func GenerateSlug(title string) string {
	s := strings.ToLower(strings.TrimSpace(title))

	re := regexp.MustCompile(`[^\w\-]+`)
	s = re.ReplaceAllString(s, "-")

	re2 := regexp.MustCompile(`-+`)
	s = re2.ReplaceAllString(s, "-")

	s = strings.Trim(s, "-")
	return s
}
