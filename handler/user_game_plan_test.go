package handler

import (
	"encoding/json"
	"kurohelperservice/db"
	"testing"
	"time"
)

func TestToPlanDateResponse(t *testing.T) {
	if toPlanDateResponse(nil) != nil {
		t.Fatal("nil date must remain nil")
	}
	date := time.Date(2026, 12, 20, 1, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	if got := toPlanDateResponse(&date); got == nil || *got != "2026-12-20" {
		t.Fatalf("unexpected date: %v", got)
	}
}

func TestToUserGamePlansResponse(t *testing.T) {
	t.Run("empty list", func(t *testing.T) {
		for _, plans := range [][]db.UserGamePlan{nil, {}} {
			encoded, err := json.Marshal(toUserGamePlansResponse(plans))
			if err != nil || string(encoded) != "[]" {
				t.Fatalf("got %s, %v", encoded, err)
			}
		}
	})
	t.Run("dates and game relations", func(t *testing.T) {
		date := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
		plans := []db.UserGamePlan{
			{ID: 2, GameErogsID: 10, PlannedStartDate: &date, SortOrder: 3, Note: "備註", CreatedAt: date, UpdatedAt: date,
				GameErogs: &db.GameErogs{ID: 10, Name: "遊戲", GameImageURL: " fallback.jpg ", BrandErogs: &db.BrandErogs{ID: 4, Name: "品牌"}}},
			{ID: 1, GameErogsID: 20},
		}
		got := toUserGamePlansResponse(plans)
		if len(got) != 2 || got[0].ID != 2 || got[1].ID != 1 {
			t.Fatal("order changed")
		}
		item := got[0]
		if item.GameErogsID != 10 || item.SortOrder != 3 || item.Note != "備註" || !item.CreatedAt.Equal(date) || !item.UpdatedAt.Equal(date) {
			t.Fatalf("incorrect fields: %#v", item)
		}
		if item.PlannedStartDate == nil || *item.PlannedStartDate != "2026-12-20" || item.PlannedEndDate != nil {
			t.Fatal("incorrect dates")
		}
		if item.GameErogs == nil || item.GameErogs.Image != "fallback.jpg" || !item.GameErogs.ImageFromGame || item.GameErogs.BrandErogs == nil || item.GameErogs.BrandErogs.Name != "品牌" {
			t.Fatal("incorrect game relations")
		}
		if got[1].GameErogs != nil {
			t.Fatal("unexpected game relation")
		}
		encoded, err := json.Marshal(got[1])
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"plannedStartDate", "plannedEndDate"} {
			if value, ok := fields[name]; !ok || value != nil {
				t.Fatalf("%s must be explicit null", name)
			}
		}
	})
}
