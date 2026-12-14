package rest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/render"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
)

type PushHandler struct {
	uc interfaces.PushUseCase
}

func NewPushHandler(uc interfaces.PushUseCase) *PushHandler {
	return &PushHandler{uc: uc}
}

func (h *PushHandler) VAPIDPublicKey() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		result, err := h.uc.VAPIDPublicKey()
		if err != nil {
			return writeError(w, r, err)
		}
		render.JSON(w, r, dto.VAPIDPublicKeyResponse{PublicKey: result.PublicKey})
		return nil
	})
}

func (h *PushHandler) Subscribe() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		var req dto.PushSubscriptionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return writeError(w, r, fmt.Errorf("%w: %w", dto.ErrInvalidRequestBody, err))
		}

		result, err := h.uc.Subscribe(r.Context(), &command.SubscribePushCommand{
			Endpoint:  req.Endpoint,
			P256dh:    req.Keys.P256dh,
			Auth:      req.Keys.Auth,
			UserAgent: r.UserAgent(),
		})
		if err != nil {
			return writeError(w, r, err)
		}

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, dto.PushSubscriptionResponse{
			ID:        result.ID.String(),
			Endpoint:  result.Endpoint,
			CreatedAt: result.CreatedAt.UTC().Format(time.RFC3339),
			UpdatedAt: result.UpdatedAt.UTC().Format(time.RFC3339),
		})
		return nil
	})
}

func (h *PushHandler) Unsubscribe() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		var req dto.UnsubscribePushRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return writeError(w, r, fmt.Errorf("%w: %w", dto.ErrInvalidRequestBody, err))
		}

		if err := h.uc.Unsubscribe(r.Context(), &command.UnsubscribePushCommand{
			Endpoint: req.Endpoint,
		}); err != nil {
			return writeError(w, r, err)
		}

		w.WriteHeader(http.StatusNoContent)
		return nil
	})
}
