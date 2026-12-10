package utils

import (
	"regexp"
	"strings"
)

var (
	matchFirstCap = regexp.MustCompile("(.)([A-Z][a-z]+)")
	matchAllCap   = regexp.MustCompile("([a-z0-9])([A-Z])")
)

// CamelToSnake đổi tên kiểu CamelCase thành snake_case, ví dụ "CreatedAt" thành "created_at".
func CamelToSnake(str string) string {
	snake := matchFirstCap.ReplaceAllString(str, "${1}_${2}")
	snake = matchAllCap.ReplaceAllString(snake, "${1}_${2}")
	return strings.ToLower(snake)
}

// NormalizeString bỏ khoảng trắng hai đầu và đổi thành chữ thường.
func NormalizeString(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
}
