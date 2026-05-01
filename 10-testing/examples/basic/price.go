package basic

import "strings"

func Total(quantity int, unitPrice float64) float64 {
	return float64(quantity) * unitPrice
}

func NormalizeStatus(status string) string {
	return strings.ToUpper(strings.TrimSpace(status))
}

func Slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "-")
	return value
}
