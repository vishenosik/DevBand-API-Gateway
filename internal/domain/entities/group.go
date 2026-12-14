package entities

import (
	"strings"

	"github.com/hashicorp/go-multierror"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type Group struct {
	base
	name        string
	description string
}

func NewGroup(variants GroupVariants, opts ...func(*Group)) *Group {
	g := &Group{
		base:        newBase(),
		name:        variants.Name,
		description: variants.Description,
	}
	for _, opt := range opts {
		opt(g)
	}
	return g
}

func CreatedGroup(variants Base) func(*Group) {
	return func(g *Group) {
		g.base = newBase(created(variants))
	}
}

func (g *Group) Name() string { return g.name }

func (g *Group) Description() string { return g.description }

func (g *Group) Update(variants GroupVariants) error {
	g.name = variants.Name
	g.description = variants.Description

	g.update()
	return g.validate()
}

type ValidatedGroup = *Validated[*Group]

type GroupVariants struct {
	Name        string
	Description string
}

func (g Group) validate() error {
	var err *multierror.Error

	if strings.TrimSpace(g.name) == "" {
		err = multierror.Append(err, xerrors.InvalidNameError("Group", g.name))
	}

	if er := g.base.validate(); er != nil {
		err = multierror.Append(err, er)
	}

	return err.ErrorOrNil()
}
