package dto

import "time"

type BrandingResponse struct {
	ServiceName string    `json:"service_name"`
	LogoURL     *string   `json:"logo_url"`
	FaviconURL  *string   `json:"favicon_url"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UpdateBrandingRequest struct {
	ServiceName string `json:"service_name"`
}
