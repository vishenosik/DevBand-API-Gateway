package dto

import "github.com/vishenosik/devband-api-gateway/internal/domain/rbac"

// MeResponse is GET /api/me — SPA reads permissions here instead of parsing the JWT.
type MeResponse struct {
	Subject     string   `json:"subject"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

func MeResponseFromClaims(claims *rbac.OIDCClaims) MeResponse {
	return MeResponse{
		Subject:     claims.Subject,
		Roles:       claims.Roles.List(),
		Permissions: claims.Roles.ListPermissions(),
	}
}
