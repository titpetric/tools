package splint

import (
	"context"

	"github.com/titpetric/tools/splint/model"
)

type Parser interface {
	Parse(ctx context.Context) (*model.DocumentRoot, error)
}
