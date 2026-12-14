package http

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

const maxResponseBodyLen = 1024

type prober struct {
	client *http.Client
}

func NewProber() repositories.Prober {
	return &prober{
		client: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (p *prober) Probe(ctx context.Context, req repositories.ProbeRequest) repositories.ProbeResponse {
	ctx, cancel := context.WithTimeout(ctx, req.Timeout)
	defer cancel()

	url := buildProbeURL(req.URL)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		msg := err.Error()
		return repositories.ProbeResponse{
			Status:       entities.CheckStatusError,
			ErrorMessage: &msg,
		}
	}

	start := time.Now()
	resp, err := p.client.Do(httpReq)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		status := entities.CheckStatusError
		if ctx.Err() != nil {
			status = entities.CheckStatusTimeout
		}
		msg := err.Error()
		return repositories.ProbeResponse{
			Status:       status,
			Latency:      time.Duration(latency) * time.Millisecond,
			ErrorMessage: &msg,
		}
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyLen))
	body := string(bodyBytes)
	code := int32(resp.StatusCode)
	if containsHTTPStatusCode(req.ExpectedHTTPStatusCodes, code) {
		return repositories.ProbeResponse{
			Status:         entities.CheckStatusOK,
			HTTPStatusCode: &code,
			ResponseBody:   &body,
			Latency:        time.Duration(latency) * time.Millisecond,
		}
	}

	msg := fmt.Sprintf("unexpected status code: %d", resp.StatusCode)
	return repositories.ProbeResponse{
		Status:         entities.CheckStatusError,
		HTTPStatusCode: &code,
		ResponseBody:   &body,
		Latency:        time.Duration(latency) * time.Millisecond,
		ErrorMessage:   &msg,
	}
}

func containsHTTPStatusCode(expected []int32, code int32) bool {
	if len(expected) == 0 {
		return code == 200
	}
	for _, item := range expected {
		if item == 0 {
			item = 200
		}
		if item == code {
			return true
		}
	}
	return false
}

func buildProbeURL(raw string) string {
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	return "https://" + raw
}
