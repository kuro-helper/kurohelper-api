package handler

import (
	"kurohelper-api/dto"
	"kurohelperservice/db"
	"reflect"
	"testing"
	"time"
)

func TestToUserGamesResponse(t *testing.T) {
	for _, input := range [][]db.UserGame{nil, {}} {
		if got := toUserGamesResponse(input); got == nil || len(got) != 0 {
			t.Fatalf("want non-nil empty games, got %#v", got)
		}
	}
	input := []db.UserGame{
		{UserID: 2, GameErogsID: 20},
		{UserID: 1, GameErogsID: 10},
	}
	want := []dto.UserGameResponse{
		{UserID: 2, GameErogsID: 20},
		{UserID: 1, GameErogsID: 10},
	}
	if got := toUserGamesResponse(input); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestToUserGameResponse(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	updated := created.Add(time.Hour)
	rating := 87.5
	base := db.UserGame{UserID: 7, GameErogsID: 11, Status: db.UserGameStatusFinished, WishListMark: true, BlackListMark: true, Rating: &rating, Comment: "評論", StartDate: &created, FinishedDate: &updated, CreatedAt: created, UpdatedAt: updated}
	wantBase := dto.UserGameResponse{UserID: 7, GameErogsID: 11, Status: 1, WishListMark: true, BlackListMark: true, Rating: &rating, Comment: "評論", StartDate: &created, FinishedDate: &updated, CreatedAt: created, UpdatedAt: updated}
	brand := &db.BrandErogs{ID: 3, Name: "品牌", Disband: true, GameCount: 8, CreatedAt: created, UpdatedAt: updated}
	wantBrand := &dto.UserGameBrandErogsResponse{ID: 3, Name: "品牌", Disband: true, GameCount: 8, CreatedAt: created, UpdatedAt: updated}
	for _, tc := range []struct {
		name string
		game *db.GameErogs
		want *dto.UserGameErogsResponse
	}{
		{"no relation", nil, nil},
		{"no brand and fallback image", &db.GameErogs{ID: 11, BrandErogsID: 3, Name: "遊戲", GameImageURL: " fallback.jpg ", CreatedAt: created, UpdatedAt: updated}, &dto.UserGameErogsResponse{ID: 11, BrandErogsID: 3, Name: "遊戲", Image: "fallback.jpg", ImageFromGame: true, CreatedAt: created, UpdatedAt: updated}},
		{"full relations", &db.GameErogs{ID: 11, BrandErogsID: 3, Name: "遊戲", Image: " erogs.jpg ", GameImageURL: "fallback.jpg", BrandErogs: brand, CreatedAt: created, UpdatedAt: updated}, &dto.UserGameErogsResponse{ID: 11, BrandErogsID: 3, Name: "遊戲", Image: "erogs.jpg", BrandErogs: wantBrand, CreatedAt: created, UpdatedAt: updated}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input, want := base, wantBase
			input.GameErogs, want.GameErogs = tc.game, tc.want
			if got := toUserGameResponse(input); !reflect.DeepEqual(got, want) {
				t.Fatalf("got %#v, want %#v", got, want)
			}
		})
	}
	if got := toUserGameResponse(db.UserGame{}); !reflect.DeepEqual(got, dto.UserGameResponse{}) {
		t.Fatalf("zero/nil fields not preserved: %#v", got)
	}
}
