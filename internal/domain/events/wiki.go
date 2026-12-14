package events

import "github.com/google/uuid"

type WikiDocumentUpdated struct {
	base
	documentID uuid.UUID
}

func NewWikiDocumentUpdated(documentID uuid.UUID) WikiDocumentUpdated {
	return WikiDocumentUpdated{
		base:       newBase(documentID),
		documentID: documentID,
	}
}

func (e WikiDocumentUpdated) EventName() string { return "wiki.document.updated" }

func (e WikiDocumentUpdated) DocumentID() uuid.UUID { return e.documentID }

type WikiDocumentDeleted struct {
	base
	documentID uuid.UUID
}

func NewWikiDocumentDeleted(documentID uuid.UUID) WikiDocumentDeleted {
	return WikiDocumentDeleted{
		base:       newBase(documentID),
		documentID: documentID,
	}
}

func (e WikiDocumentDeleted) EventName() string { return "wiki.document.deleted" }

func (e WikiDocumentDeleted) DocumentID() uuid.UUID { return e.documentID }

type WikiTreeUpdated struct {
	base
}

func NewWikiTreeUpdated() WikiTreeUpdated {
	return WikiTreeUpdated{
		base: newBase(uuid.Nil),
	}
}

func (e WikiTreeUpdated) EventName() string { return "wiki.tree.updated" }
