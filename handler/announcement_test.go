package handler

import (
	"kurohelper-api/dto"
	"kurohelperservice/db"
	"reflect"
	"testing"
	"time"
)

func TestOptionalTrimmedPtr(t *testing.T) {
	if got := optionalTrimmedPtr(nil); got != nil {
		t.Fatalf("nil input: got %v", got)
	}
	for _, tc := range []struct{ input, want string }{
		{"", ""}, {" \t\n", ""}, {" 標題 \n", "標題"}, {"a b", "a b"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			input := tc.input
			got := optionalTrimmedPtr(&input)
			if tc.want == "" {
				if got != nil {
					t.Fatalf("got %q, want nil", *got)
				}
			} else {
				if got == nil || *got != tc.want {
					t.Fatalf("got %v, want %q", got, tc.want)
				}
				*got = "changed"
			}
			if input != tc.input {
				t.Fatal("input was mutated")
			}
		})
	}
}

func TestToAnnouncementResponse(t *testing.T) {
	icon, thumbnail, image := "icon", "thumbnail", "image"
	date := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	for _, optional := range []bool{false, true} {
		input := db.Announcement{ID: 1, Category: "公告", Title: "標題", Content: "內文", CreatedAt: date, UpdatedAt: date.Add(time.Hour)}
		want := dto.AnnouncementResponse{ID: 1, Category: "公告", Title: "標題", Content: "內文", CreatedAt: date, UpdatedAt: date.Add(time.Hour)}
		if optional {
			input.Icon, input.Thumbnail, input.Image = &icon, &thumbnail, &image
			want.Icon, want.Thumbnail, want.Image = &icon, &thumbnail, &image
		}
		if got := toAnnouncementResponse(input); !reflect.DeepEqual(got, want) {
			t.Fatalf("optional=%v: got %#v, want %#v", optional, got, want)
		}
	}
}
