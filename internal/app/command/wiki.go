package command

import "github.com/google/uuid"

type CreateWikiSectionCommand struct {
	ParentID *uuid.UUID
	Title    string
}

type UpdateWikiSectionCommand struct {
	ID    uuid.UUID
	Title string
}

type DeleteWikiSectionCommand struct {
	ID uuid.UUID
}

type CreateWikiDocumentCommand struct {
	SectionID uuid.UUID
	Title     string
	Content   string
}

type UpdateWikiDocumentCommand struct {
	ID      uuid.UUID
	Title   *string
	Content *string
}

type DeleteWikiDocumentCommand struct {
	ID uuid.UUID
}
