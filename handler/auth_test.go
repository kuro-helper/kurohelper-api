package handler

import (
	"kurohelper-api/dto"
	"kurohelper-api/session"
	"kurohelperservice/db"
	"reflect"
	"testing"
	"time"
)

func TestToAuthUser(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	updated := created.Add(time.Hour)
	id := "123456789012345678"
	for _, discord := range []*string{nil, &id} {
		wantID := ""
		if discord != nil {
			wantID = *discord
		}
		t.Run("discord="+wantID, func(t *testing.T) {
			want := dto.AuthUser{ID: 9, UserName: "account", NickName: "暱稱", DiscordID: wantID, Avatar: "avatar", Description: "簡介", Role: 5, CreatedAt: created, UpdatedAt: updated}
			u := db.User{ID: 9, Name: "暱稱", DiscordID: discord, Avatar: "avatar", Description: "簡介", Role: 5, CreatedAt: created, UpdatedAt: updated}
			if got := toAuthUser(u, "account"); !reflect.DeepEqual(got, want) {
				t.Fatalf("database model conversion: got %#v, want %#v", got, want)
			}
		})
	}
}

func TestAuthUserFromSession(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	updated := created.Add(time.Hour)
	for _, discordID := range []string{"", "123456789012345678"} {
		t.Run("discord="+discordID, func(t *testing.T) {
			input := session.User{
				ID:          9,
				UserName:    "account",
				NickName:    "暱稱",
				DiscordID:   discordID,
				Avatar:      "avatar",
				Description: "簡介",
				Role:        5,
				CreatedAt:   created,
				UpdatedAt:   updated,
			}
			want := dto.AuthUser{
				ID:          9,
				UserName:    "account",
				NickName:    "暱稱",
				DiscordID:   discordID,
				Avatar:      "avatar",
				Description: "簡介",
				Role:        5,
				CreatedAt:   created,
				UpdatedAt:   updated,
			}
			if got := authUserFromSession(input); !reflect.DeepEqual(got, want) {
				t.Fatalf("got %#v, want %#v", got, want)
			}
		})
	}
}
