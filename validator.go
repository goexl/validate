package validate

import (
	"context"
)

type Validator interface {
	Validate(context.Context, any) error
}
