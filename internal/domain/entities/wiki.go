package entities

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/hashicorp/go-multierror"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

const (
	maxWikiTitleLen            = 200
	DefaultWikiDocumentContent = `{"type":"doc","content":[{"type":"paragraph"}]}`
)

type WikiSection struct {
	base
	parentID  *uuid.UUID
	title     string
	sortOrder int32
}

type WikiSectionVariants struct {
	ParentID  *uuid.UUID
	Title     string
	SortOrder int32
}

func NewWikiSection(variants WikiSectionVariants, opts ...func(*WikiSection)) *WikiSection {
	s := &WikiSection{
		base:      newBase(),
		parentID:  cloneUUIDPtr(variants.ParentID),
		title:     strings.TrimSpace(variants.Title),
		sortOrder: variants.SortOrder,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func CreatedWikiSection(variants Base) func(*WikiSection) {
	return func(s *WikiSection) {
		s.base = newBase(created(variants))
	}
}

func (s *WikiSection) ParentID() *uuid.UUID { return cloneUUIDPtr(s.parentID) }

func (s *WikiSection) Title() string { return s.title }

func (s *WikiSection) SortOrder() int32 { return s.sortOrder }

func (s *WikiSection) Update(variants WikiSectionVariants) error {
	s.parentID = cloneUUIDPtr(variants.ParentID)
	s.title = strings.TrimSpace(variants.Title)
	s.sortOrder = variants.SortOrder

	s.update()
	return s.validate()
}

type ValidatedWikiSection = *Validated[*WikiSection]

func (s WikiSection) validate() error {
	var err *multierror.Error

	if s.title == "" {
		err = multierror.Append(err, xerrors.WikiTitleRequiredError())
	}
	if utf8.RuneCountInString(s.title) > maxWikiTitleLen {
		err = multierror.Append(err, xerrors.WikiTitleTooLongError())
	}

	if er := s.base.validate(); er != nil {
		err = multierror.Append(err, er)
	}

	return err.ErrorOrNil()
}

type WikiDocument struct {
	base
	sectionID uuid.UUID
	title     string
	content   string
}

type WikiDocumentVariants struct {
	SectionID uuid.UUID
	Title     string
	Content   string
}

func NewWikiDocument(variants WikiDocumentVariants, opts ...func(*WikiDocument)) *WikiDocument {
	d := &WikiDocument{
		base:      newBase(),
		sectionID: variants.SectionID,
		title:     strings.TrimSpace(variants.Title),
		content:   variants.Content,
	}
	for _, opt := range opts {
		opt(d)
	}
	return d
}

func CreatedWikiDocument(variants Base) func(*WikiDocument) {
	return func(d *WikiDocument) {
		d.base = newBase(created(variants))
	}
}

func (d *WikiDocument) SectionID() uuid.UUID { return d.sectionID }

func (d *WikiDocument) Title() string { return d.title }

func (d *WikiDocument) Content() string { return d.content }

func (d *WikiDocument) Update(variants WikiDocumentVariants) error {
	d.sectionID = variants.SectionID
	d.title = strings.TrimSpace(variants.Title)
	d.content = variants.Content

	d.update()
	return d.validate()
}

type ValidatedWikiDocument = *Validated[*WikiDocument]

func (d WikiDocument) validate() error {
	var err *multierror.Error

	if d.sectionID == uuid.Nil {
		err = multierror.Append(err, xerrors.InvalidIDError())
	}
	if d.title == "" {
		err = multierror.Append(err, xerrors.WikiTitleRequiredError())
	}
	if utf8.RuneCountInString(d.title) > maxWikiTitleLen {
		err = multierror.Append(err, xerrors.WikiTitleTooLongError())
	}
	if er := validateWikiContent(d.content); er != nil {
		err = multierror.Append(err, er)
	}

	if er := d.base.validate(); er != nil {
		err = multierror.Append(err, er)
	}

	return err.ErrorOrNil()
}

func validateWikiContent(content string) error {
	raw := []byte(content)
	if !json.Valid(raw) {
		return xerrors.WikiContentInvalidError()
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return xerrors.WikiContentInvalidError()
	}
	return nil
}
