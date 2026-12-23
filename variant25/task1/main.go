package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MinLength, StrongLength = 6, 12

// Check оценивает пароль: баллы, уровень и чего не хватает.
func Check(password string) (score int, level, missing string) {
	length := utf8.RuneCountInString(password)
	if length < MinLength {
		return 0, "too short", "-"
	}

	var lower, upper, digit, symbol bool
	for _, r := range password {
		switch {
		case unicode.IsLower(r):
			lower = true
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsDigit(r):
			digit = true
		case unicode.IsLetter(r), unicode.IsSpace(r):
			// буквы без регистра и пробелы баллов не дают
		default:
			symbol = true
		}
	}

	criteria := []struct {
		ok   bool
		name string
	}{
		{lower, "lowercase"},
		{upper, "uppercase"},
		{digit, "digit"},
		{symbol, "symbol"},
		{length >= StrongLength, "12+ characters"},
	}

	var absent []string
	for _, c := range criteria {
		if c.ok {
			score++
		} else {
			absent = append(absent, c.name)
		}
	}

	switch score {
	case 5:
		level = "very strong"
	case 4:
		level = "strong"
	case 3:
		level = "medium"
	default:
		level = "weak"
	}

	missing = "-"
	if len(absent) > 0 {
		missing = strings.Join(absent, ", ")
	}
	return score, level, missing
}

func main() {
	passwords := []string{
		"abc",
		"password",
		"Passw0rd",
		"Passw0rd!",
		"correct horse battery",
		"Құпия-Сөз-2026",
	}
	for _, p := range passwords {
		score, level, missing := Check(p)
		fmt.Printf("%-24q score=%d %s missing: %s\n", p, score, level, missing)
	}
}
