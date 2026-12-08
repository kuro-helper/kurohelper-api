package handler

import (
	"kurohelper-api/dto"
	"kurohelperservice/db"
	"reflect"
	"testing"
	"time"
)

func TestToFinishedUserGamesResponse(t *testing.T) {
	for _, input := range [][]db.UserGame{nil, {}} {
		if got := toFinishedUserGamesResponse(input); got == nil || len(got) != 0 {
			t.Fatalf("want non-nil empty finished games, got %#v", got)
		}
	}
	date := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	input := []db.UserGame{
		{UserID: 2, GameErogsID: 20, StartDate: &date, FinishedDate: &date, User: &db.User{Name: "玩家"}, GameErogs: &db.GameErogs{ID: 20, Image: "image.jpg"}},
		{UserID: 1, GameErogsID: 10},
	}
	want := []dto.FinishedUserGameResponse{
		{UserID: 2, NickName: "玩家", GameErogsID: 20, StartDate: &date, FinishedDate: &date, GameErogs: &dto.UserGameErogsResponse{ID: 20, Image: "image.jpg"}},
		{UserID: 1, GameErogsID: 10},
	}
	if got := toFinishedUserGamesResponse(input); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}
