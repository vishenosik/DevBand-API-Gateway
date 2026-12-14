package generated

import (
	"time"

	"github.com/99designs/gqlgen/graphql"
)

// OmittableTime is a named alias for graphql.Omittable[*time.Time].
// gqlgen's type parser splits on '.' and cannot parse Omittable[*time.Time] in gqlgen.yml.
type OmittableTime = graphql.Omittable[*time.Time]
