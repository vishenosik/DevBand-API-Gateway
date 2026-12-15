package events

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func TestNewDutyReminderRequestedCopiesAssignments(t *testing.T) {
	t.Parallel()

	memberID := uuid.Must(uuid.NewV7())
	assignments := []DutyReminderAssignment{{
		MemberID:         memberID,
		DisplayName:      "Alex",
		TelegramUsername: "alex",
		Role:             entities.DutyMemberRoleDev,
	}}
	got := NewDutyReminderRequested("2024-12-15", assignments)
	assignments[0].DisplayName = "mutated"

	require.Equal(t, "duty.reminder.requested", got.EventName())
	require.Equal(t, uuid.Nil, got.AggregateID())
	require.Equal(t, "2024-12-15", got.DateLabel)
	require.Len(t, got.Assignments, 1)
	require.Equal(t, "Alex", got.Assignments[0].DisplayName)
	require.Equal(t, memberID, got.Assignments[0].MemberID)
}

func TestWikiDocumentEvents(t *testing.T) {
	t.Parallel()

	docID := uuid.Must(uuid.NewV7())
	before := time.Now().Add(-time.Second)

	updated := NewWikiDocumentUpdated(docID)
	deleted := NewWikiDocumentDeleted(docID)
	tree := NewWikiTreeUpdated()
	after := time.Now().Add(time.Second)

	require.Equal(t, "wiki.document.updated", updated.EventName())
	require.Equal(t, docID, updated.AggregateID())
	require.Equal(t, docID, updated.DocumentID())

	require.Equal(t, "wiki.document.deleted", deleted.EventName())
	require.Equal(t, docID, deleted.DocumentID())

	require.Equal(t, "wiki.tree.updated", tree.EventName())
	require.Equal(t, uuid.Nil, tree.AggregateID())
	require.NotEqual(t, uuid.Nil, tree.EventID())

	require.False(t, updated.OccurredAt().Before(before))
	require.False(t, updated.OccurredAt().After(after))
}

func TestWikiEventIDsAreUnique(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	a := NewWikiDocumentUpdated(id)
	b := NewWikiDocumentUpdated(id)
	require.NotEqual(t, a.EventID(), b.EventID())
}
