package report

import "fmt"

func Build(label string, total int) string {
	return fmt.Sprintf("%s=%d", label, total)
}
