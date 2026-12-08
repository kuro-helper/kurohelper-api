package main

import (
	"os"
	"reflect"
	"testing"
)

func TestParseAllowOrigins(t *testing.T) {
	for _, tc := range []struct {
		name, raw string
		want      []string
	}{
		{"empty", "", nil},
		{"whitespace", " \t\n", nil},
		{"separators only", ", ,,,", nil},
		{"single", "https://example.test", []string{"https://example.test"}},
		{"trim and skip empty", " https://a.test , , https://b.test,", []string{"https://a.test", "https://b.test"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseAllowOrigins(tc.raw); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestEnvInt(t *testing.T) {
	const key = "KUROHELPER_TEST_ENV_INT"
	for _, tc := range []struct {
		name, raw string
		want      int
	}{
		{"empty", "", 17}, {"whitespace", " \t", 17},
		{"integer", "42", 42}, {"trim", " 42\n", 42},
		{"zero", "0", 0}, {"negative", "-3", -3},
		{"invalid", "abc", 17}, {"decimal", "1.5", 17},
		{"overflow", "999999999999999999999999999999999", 17},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(key, tc.raw)
			if got := envInt(key, 17); got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
	t.Run("unset", func(t *testing.T) {
		t.Setenv(key, "temporary") // Restore the original environment at cleanup.
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
		if got := envInt(key, 17); got != 17 {
			t.Fatalf("got %d, want 17", got)
		}
	})
}
