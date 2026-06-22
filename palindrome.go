package main

import (
	"strings"
	"unicode"
)

// Result describes one candidate after normalization.
type Result struct {
	Input        string
	Normalized   string
	IsPalindrome bool
	Letters      int
}

// Normalize keeps letters and digits, folds case, and drops punctuation.
func Normalize(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// IsPalindrome compares normalized runes from both ends.
func IsPalindrome(s string) bool {
	runes := []rune(Normalize(s))
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}

// Analyze returns normalized text plus a palindrome verdict.
func Analyze(s string) Result {
	normalized := Normalize(s)
	return Result{
		Input:        s,
		Normalized:   normalized,
		IsPalindrome: isNormalizedPalindrome(normalized),
		Letters:      len([]rune(normalized)),
	}
}

func isNormalizedPalindrome(s string) bool {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}
