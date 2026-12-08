package handler

import (
	"reflect"
	"testing"
)

func TestSplitErogsMusicNames(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{"", []string{}}, {" , 無, \t,", []string{}},
		{" 歌手甲,歌手乙 ,無, , 歌手甲 ", []string{"歌手甲", "歌手乙", "歌手甲"}},
		{"無名", []string{"無名"}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			if got := splitErogsMusicNames(tc.input); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}
