package handler

import (
	"errors"
	"kurohelper-api/dto"
	"kurohelper-api/session"
	"kurohelperservice/db"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func GetUserGamePlansHandler(c fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	userID, err := strconv.Atoi(id)
	if err != nil || userID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{Message: "id 格式錯誤", Data: nil})
	}
	user, err := db.GetUser(db.Dbs, strconv.Itoa(userID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(dto.TResponse[any]{Message: "找不到該使用者", Data: nil})
		}
		slog.Error("GetUserGamePlansHandler GetUser", "err", err, "userId", userID)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.TResponse[any]{Message: "發生錯誤，請稍後再試", Data: nil})
	}
	me := session.LoadUser(c)
	if user.PrivateGameData && (me == nil || me.ID != userID) {
		return c.Status(fiber.StatusForbidden).JSON(dto.TResponse[any]{Message: "無權查看該使用者的預定清單", Data: nil})
	}
	plans, err := db.GetUserGamePlansByUserID(db.Dbs, userID)
	if err != nil {
		slog.Error("GetUserGamePlansByUserID", "err", err, "userId", userID)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.TResponse[any]{Message: "發生錯誤，請稍後再試", Data: nil})
	}
	return c.Status(fiber.StatusOK).JSON(dto.TResponse[dto.GetUserGamePlansResponse]{
		Message: "ok",
		Data:    dto.GetUserGamePlansResponse{UserID: userID, Plans: toUserGamePlansResponse(plans)},
	})
}

func toUserGamePlansResponse(plans []db.UserGamePlan) []dto.UserGamePlanResponse {
	items := make([]dto.UserGamePlanResponse, 0, len(plans))
	for _, plan := range plans {
		items = append(items, dto.UserGamePlanResponse{
			ID: plan.ID, GameErogsID: plan.GameErogsID,
			PlannedStartDate: toPlanDateResponse(plan.PlannedStartDate),
			PlannedEndDate:   toPlanDateResponse(plan.PlannedEndDate),
			SortOrder:        plan.SortOrder, Note: plan.Note,
			CreatedAt: plan.CreatedAt, UpdatedAt: plan.UpdatedAt,
			GameErogs: toUserGameErogsResponse(plan.GameErogs),
		})
	}
	return items
}

func toPlanDateResponse(date *time.Time) *string {
	if date == nil {
		return nil
	}
	value := date.Format(time.DateOnly)
	return &value
}
