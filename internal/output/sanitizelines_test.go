package output

import "testing"

func TestSanitizeLines(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain", "a\nb", "a\nb"},
		{"empty", "", ""},
		{"blank and indented lines kept", "a\n\n  b", "a\n\n  b"},
		{"escape sequence", "a\x1b[31mb\nc", `a\x1b[31mb` + "\nc"},
		{"carriage return", "a\rb\nc", `a\rb` + "\nc"},
		{"invalid utf-8", "a\xff\nb", `a\xff` + "\nb"},
		{"backslash passes", `a\d` + "\nb", `a\d` + "\nb"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := SanitizeLines(tc.in); got != tc.want {
				t.Errorf("SanitizeLines(%q) = %q, want %q",
					tc.in, got, tc.want)
			}
		})
	}
}
