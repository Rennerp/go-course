package validator

func Required(value string) bool {
	return value != ""
}
