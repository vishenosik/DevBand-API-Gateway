package interfaces

import "context"

type Cleanup interface {
	Run(ctx context.Context) error
}
