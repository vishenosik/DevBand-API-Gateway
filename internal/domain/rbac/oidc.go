package rbac

// OIDCClaims are the verified JWT claims needed by the API layer.
type OIDCClaims struct {
	Subject string
	// Roles are mapped client roles from resource_access.<client_id>.roles.
	// Unknown JWT role names are omitted.
	Roles Roles
}
