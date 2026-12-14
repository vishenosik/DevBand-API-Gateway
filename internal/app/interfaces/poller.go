package interfaces

import "context"

type Poller interface {
	Run(ctx context.Context) error
}
