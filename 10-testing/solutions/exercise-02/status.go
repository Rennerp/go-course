package exercise02

import "strings"

func NormalizeStatus(status string) string {
	return strings.ToUpper(strings.TrimSpace(status))
}
