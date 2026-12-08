package handler

import (
	"testing"
)

func TestResolveErogsDisplayImage(t *testing.T) {
	for _, tc := range []struct {
		name, erogs, fallback, want string
		fromGame                    bool
	}{
		{"prefer erogs", " erogs.jpg ", "game.jpg", "erogs.jpg", false},
		{"fallback", "", " game.jpg ", "game.jpg", true},
		{"blank erogs", " \t", "game.jpg", "game.jpg", true},
		{"both empty", "", "", "", true},
		{"both whitespace", "\t", " \n", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			image, fromGame := resolveErogsDisplayImage(tc.erogs, tc.fallback)
			if image != tc.want || fromGame != tc.fromGame {
				t.Fatalf("got (%q, %v), want (%q, %v)", image, fromGame, tc.want, tc.fromGame)
			}
		})
	}
}
