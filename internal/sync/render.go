package sync

import (
	"fmt"
	"io"
	"time"

	"github.com/shigindo-inc/aikata/internal/config"
	"github.com/shigindo-inc/aikata/internal/scaffold"
)

// renderer renders the current templates as of any date, and keeps each
// result.
type renderer struct {
	plan scaffold.Options
	days map[string]map[string]string
}

func newRenderer(plan scaffold.Options) *renderer {
	return &renderer{plan: plan, days: make(map[string]map[string]string)}
}

// on returns the documents by path, with every template date set to date.
func (r *renderer) on(date string) (map[string]string, error) {
	if documents, ok := r.days[date]; ok {
		return documents, nil
	}
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return nil, fmt.Errorf("render templates: %w", err)
	}
	plan := r.plan
	plan.Clock = func() time.Time { return day }
	documents, err := scaffold.Render(plan)
	if err != nil {
		return nil, fmt.Errorf("render templates as of %s: %w", date, err)
	}
	// Rendered too, but not template-derived documents.
	delete(documents, config.PrimaryDir+"/"+config.ManifestFilename)
	delete(documents, config.PrimaryDir+"/"+config.Filename)
	r.days[date] = documents
	// The first rendering already printed any fallback notice.
	r.plan.Stdout = io.Discard
	return documents, nil
}
