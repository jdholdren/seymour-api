package worker

import (
	"context"
	"encoding/json"

	"github.com/jdholdren/seymour/internal/seymour"
)

const WorkTypeNoop seymour.WorkType = "noop"

// handleNoop completes work without inspecting its input.
func (h Handler) handleNoop(_ context.Context, _ seymour.WorkItem) (*json.RawMessage, error) {
	return nil, nil
}
