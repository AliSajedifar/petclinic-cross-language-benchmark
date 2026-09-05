package services

import "time"

type Clock func() time.Time

func NewFixedClock(instant time.Time) Clock {
	fixed := instant.UTC()
	return func() time.Time { return fixed }
}

func totalPages(total int) int {
	return (total + PageSize - 1) / PageSize
}

func trimASCIIWhitespace(value string) string {
	start := 0
	for start < len(value) && isASCIIWhitespace(value[start]) {
		start++
	}
	end := len(value)
	for end > start && isASCIIWhitespace(value[end-1]) {
		end--
	}
	return value[start:end]
}

func isASCIIWhitespace(value byte) bool {
	switch value {
	case ' ', '\t', '\n', '\r', '\f', '\v':
		return true
	default:
		return false
	}
}

func asciiFold(value string) string {
	buf := []byte(value)
	for i, value := range buf {
		if value >= 'A' && value <= 'Z' {
			buf[i] = value + ('a' - 'A')
		}
	}
	return string(buf)
}

func isGregorianDate(value string) (time.Time, bool) {
	if len(value) != len("2006-01-02") || value[4] != '-' || value[7] != '-' {
		return time.Time{}, false
	}
	for index, value := range []byte(value) {
		if index == 4 || index == 7 {
			continue
		}
		if value < '0' || value > '9' {
			return time.Time{}, false
		}
	}
	parsed, err := time.Parse("2006-01-02", value)
	return parsed, err == nil
}

func isASCIIPhone(value string) bool {
	if len(value) != 10 {
		return false
	}
	for _, digit := range []byte(value) {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}
