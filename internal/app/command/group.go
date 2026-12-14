package command

import "github.com/google/uuid"

type CreateGroupCommand struct {
	Name        string
	Description string
}

type UpdateGroupCommand struct {
	ID          uuid.UUID
	Name        *string
	Description *string
}

type DeleteGroupCommand struct {
	ID uuid.UUID
}

// OptionalGroupID is a tri-state group assignment for service updates.
// Set=false means omit (no change). Set=true && Value=nil means unassign.
type OptionalGroupID struct {
	Set   bool
	Value *uuid.UUID
}
