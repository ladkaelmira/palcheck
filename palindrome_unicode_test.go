package main

import "testing"

func TestUnicodePalindromes(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"été", true},
		{"Café", false},
		{"東京京東", true},
		{"１２３２１", true},
	}
	for _, tc := range cases {
		if got := IsPalindrome(tc.in); got != tc.want {
			t.Fatalf("IsPalindrome(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
