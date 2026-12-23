package dto

import (
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

func ToDbCreateGroupParams(group entities.ValidatedGroup) db.CreateGroupParams {
	g := group.Value
	return db.CreateGroupParams{
		ID:          g.ID(),
		Name:        g.Name(),
		Description: textFromString(g.Description()),
		CreatedAt:   timestamptzFromTime(g.CreatedAt()),
		UpdatedAt:   timestamptzFromTime(g.UpdatedAt()),
	}
}

func ToDbUpdateGroupParams(group entities.ValidatedGroup) db.UpdateGroupParams {
	g := group.Value
	return db.UpdateGroupParams{
		ID:          g.ID(),
		Name:        g.Name(),
		Description: textFromString(g.Description()),
		UpdatedAt:   timestamptzFromTime(g.UpdatedAt()),
	}
}

func FromDbGroup(row db.ServiceGroup) *entities.Group {
	return entities.NewGroup(
		entities.GroupVariants{
			Name:        row.Name,
			Description: stringFromText(row.Description),
		},
		entities.CreatedGroup(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func FromDbGroupList(rows []db.ServiceGroup) []*entities.Group {
	out := make([]*entities.Group, len(rows))
	for i, row := range rows {
		out[i] = FromDbGroup(row)
	}
	return out
}
