package handler

import (
	"kurohelper-api/dto"
	"kurohelperservice/db"
	"reflect"
	"testing"
	"time"
)

func TestToArticleResponse(t *testing.T) {
	date := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	for _, withUser := range []bool{false, true} {
		for _, withGame := range []bool{false, true} {
			input := db.UserGameArticle{UserID: 1, GameErogsID: 2, Title: "標題", Content: "內容\n", CreatedAt: date, UpdatedAt: date.Add(time.Hour)}
			want := dto.ArticleResponse{UserID: 1, GameErogsID: 2, Title: "標題", Content: "內容\n", CreatedAt: date, UpdatedAt: date.Add(time.Hour)}
			if withUser {
				input.User = &db.User{ID: 1, Name: "暱稱", Avatar: "avatar"}
				want.User = &dto.ArticleUserResponse{ID: 1, NickName: "暱稱", Avatar: "avatar"}
			}
			if withGame {
				input.GameErogs = &db.GameErogs{ID: 2, BrandErogsID: 3, Name: "遊戲", Image: "image", Category: "category", CreatedAt: date, UpdatedAt: date}
				want.GameErogs = &dto.GameErogsResponse{ID: 2, BrandErogsID: 3, Name: "遊戲", Image: "image", Category: "category", CreatedAt: date, UpdatedAt: date}
			}
			if got := toArticleResponse(input); !reflect.DeepEqual(got, want) {
				t.Fatalf("user=%v game=%v: got %#v, want %#v", withUser, withGame, got, want)
			}
		}
	}
}
