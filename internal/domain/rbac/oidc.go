package rbac

// OIDCClaims are the verified JWT claims needed by the API layer.
type OIDCClaims struct {
	Subject string
	// Roles are mapped from the identity provider's token claims.
	// Unknown JWT role names are omitted.
	Roles Roles
}
