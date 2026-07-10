package main

import "testing"

func TestNormalize(t *testing.T) {
	cases := []struct{ in, want string }{
		{"A man, a plan, a canal: Panama", "amanaplanacanalpanama"},
		{"No lemon, no melon!", "nolemonnomelon"},
		{"", ""},
		{"12321", "12321"},
		{"Café", "café"},
		{"...", ""},
	}
	for _, tc := range cases {
		if got := Normalize(tc.in); got != tc.want {
			t.Fatalf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestIsPalindrome(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"a-man-a-plan", false},
		{"A man, a plan, a canal: Panama", true},
		{"No lemon, no melon", true},
		{"palcheck", false},
		{"", true},
		{"Was it a car or a cat I saw?", true},
	}
	for _, tc := range cases {
		if got := IsPalindrome(tc.in); got != tc.want {
			t.Fatalf("IsPalindrome(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestAnalyze(t *testing.T) {
	got := Analyze("A man, a plan, a canal: Panama")
	if !got.IsPalindrome {
		t.Fatal("expected palindrome verdict")
	}
	if got.Normalized != "amanaplanacanalpanama" {
		t.Fatalf("normalized = %q", got.Normalized)
	}
	if got.Letters != 21 {
		t.Fatalf("letters = %d, want 21", got.Letters)
	}
}
