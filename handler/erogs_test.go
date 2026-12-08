package handler

import (
	"testing"
)

func TestEscapeLikePattern(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"", ""}, {"遊戲 title", "遊戲 title"},
		{"%", `\%`}, {"_", `\_`}, {`\`, `\\`},
		{`a\b%_遊戲`, `a\\b\%\_遊戲`},
	} {
		t.Run(tc.input, func(t *testing.T) {
			if got := escapeLikePattern(tc.input); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
