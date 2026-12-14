package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

type TelegramHandler struct {
	uc interfaces.TelegramUseCase
}

func NewTelegramHandler(uc interfaces.TelegramUseCase) *TelegramHandler {
	return &TelegramHandler{uc: uc}
}

func (h *TelegramHandler) GetBot() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		result, err := h.uc.GetBot(r.Context())
		if err != nil {
			return writeTelegramError(w, r, err)
		}
		render.JSON(w, r, botResponse(result))
		return nil
	})
}

func (h *TelegramHandler) ValidateBot() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		result, err := h.uc.ValidateBot(r.Context())
		if err != nil {
			return writeTelegramError(w, r, err)
		}
		render.JSON(w, r, botResponse(result))
		return nil
	})
}

func (h *TelegramHandler) ListChats() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		items, err := h.uc.ListChats(r.Context())
		if err != nil {
			return writeTelegramError(w, r, err)
		}
		out := make([]dto.TelegramChatResponse, len(items))
		for i, item := range items {
			out[i] = chatResponse(item)
		}
		render.JSON(w, r, out)
		return nil
	})
}

func (h *TelegramHandler) SetChatEnabled() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			return writeError(w, r, fmt.Errorf("%w: %w", dto.ErrInvalidID, err))
		}
		var req dto.TelegramChatEnabledRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return writeError(w, r, fmt.Errorf("%w: %w", dto.ErrInvalidRequestBody, err))
		}
		result, err := h.uc.SetChatEnabled(r.Context(), &command.SetTelegramChatEnabledCommand{
			ID:      id,
			Enabled: req.Enabled,
		})
		if err != nil {
			return writeTelegramError(w, r, err)
		}
		render.JSON(w, r, chatResponse(result))
		return nil
	})
}

func (h *TelegramHandler) DeleteChat() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			return writeError(w, r, fmt.Errorf("%w: %w", dto.ErrInvalidID, err))
		}
		if err := h.uc.DeleteChat(r.Context(), &command.DeleteTelegramChatCommand{ID: id}); err != nil {
			return writeTelegramError(w, r, err)
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	})
}

func (h *TelegramHandler) ListTemplates() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		items, err := h.uc.ListTemplates(r.Context())
		if err != nil {
			return writeTelegramError(w, r, err)
		}
		out := make([]dto.TelegramTemplateResponse, len(items))
		for i, item := range items {
			out[i] = templateResponse(item)
		}
		render.JSON(w, r, out)
		return nil
	})
}

func (h *TelegramHandler) GetTemplate() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		purpose, err := parseTemplatePurpose(chi.URLParam(r, "purpose"))
		if err != nil {
			return writeError(w, r, err)
		}
		result, err := h.uc.GetTemplate(r.Context(), purpose)
		if err != nil {
			return writeTelegramError(w, r, err)
		}
		render.JSON(w, r, templateResponse(result))
		return nil
	})
}

func (h *TelegramHandler) UpsertTemplate() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		purpose, err := parseTemplatePurpose(chi.URLParam(r, "purpose"))
		if err != nil {
			return writeError(w, r, err)
		}
		var req dto.TelegramTemplateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return writeError(w, r, fmt.Errorf("%w: %w", dto.ErrInvalidRequestBody, err))
		}
		enabled := true
		if req.Enabled != nil {
			enabled = *req.Enabled
		}
		result, err := h.uc.UpsertTemplate(r.Context(), &command.UpsertTelegramTemplateCommand{
			Purpose: purpose,
			Name:    req.Name,
			Body:    req.Body,
			Enabled: enabled,
		})
		if err != nil {
			return writeTelegramError(w, r, err)
		}
		render.JSON(w, r, templateResponse(result))
		return nil
	})
}

func (h *TelegramHandler) PreviewTemplate() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		purpose, err := parseTemplatePurpose(chi.URLParam(r, "purpose"))
		if err != nil {
			return writeError(w, r, err)
		}
		var req dto.TelegramTemplatePreviewRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return writeError(w, r, fmt.Errorf("%w: %w", dto.ErrInvalidRequestBody, err))
		}
		result, err := h.uc.PreviewTemplate(r.Context(), &command.PreviewTelegramTemplateCommand{
			Purpose: purpose,
			Body:    req.Body,
		})
		if err != nil {
			return writeTelegramError(w, r, err)
		}
		render.JSON(w, r, dto.TelegramPreviewResponse{Text: result.Text})
		return nil
	})
}

func parseTemplatePurpose(raw string) (entities.TelegramTemplatePurpose, error) {
	purpose := entities.TelegramTemplatePurpose(raw)
	if purpose != entities.TelegramTemplatePurposeStatusChanged &&
		purpose != entities.TelegramTemplatePurposeDutyReminder {
		return "", xerrors.ErrValidation
	}
	return purpose, nil
}

func writeTelegramError(w http.ResponseWriter, r *http.Request, err error) error {
	if !isExpectedClientError(err) {
		slog.ErrorContext(r.Context(), "telegram handler", logs.Error(err))
	}
	return writeError(w, r, err)
}

func isExpectedClientError(err error) bool {
	return errors.Is(err, xerrors.ErrNotFound) ||
		errors.Is(err, xerrors.ErrValidation) ||
		errors.Is(err, xerrors.ErrConflict) ||
		errors.Is(err, dto.ErrInvalidID) ||
		errors.Is(err, dto.ErrInvalidRequestBody)
}

func botResponse(result *common.TelegramBotResult) dto.TelegramBotResponse {
	return dto.TelegramBotResponse{
		Configured:  result.Configured,
		BotUsername: result.BotUsername,
		BotID:       result.BotID,
	}
}

func chatResponse(result *common.TelegramChatResult) dto.TelegramChatResponse {
	return dto.TelegramChatResponse{
		ID:        result.ID.String(),
		ChatID:    result.ChatID,
		Title:     result.Title,
		ChatType:  string(result.ChatType),
		Username:  result.Username,
		Enabled:   result.Enabled,
		CreatedAt: result.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: result.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func templateResponse(result *common.TelegramTemplateResult) dto.TelegramTemplateResponse {
	return dto.TelegramTemplateResponse{
		ID:        result.ID.String(),
		Purpose:   string(result.Purpose),
		Name:      result.Name,
		Body:      result.Body,
		Enabled:   result.Enabled,
		CreatedAt: result.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: result.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
