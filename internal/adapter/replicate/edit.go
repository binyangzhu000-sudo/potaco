package replicate

import (
	"context"

	"github.com/ncxton/potaco/internal/adapter"
)

// Edit returns ErrEditNotSupported because Replicate edit inputs are model-specific.
func (a *Adapter) Edit(context.Context, adapter.EditRequest) (*adapter.GenerateResponse, error) {
	return nil, adapter.ErrEditNotSupported
}
