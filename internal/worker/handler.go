package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jdholdren/seymour/internal/seymour"
	"github.com/jdholdren/seymour/internal/sync"
)

// Handler dispatches leased work items to the implementation for their type.
type Handler struct {
	feeds seymour.FeedService
}

func NewHandler(feeds seymour.FeedService) Handler {
	return Handler{feeds: feeds}
}

// Handle routes a leased item by type and returns the JSON result to persist on completion.
func (h Handler) Handle(ctx context.Context, item seymour.WorkItem) (*json.RawMessage, error) {
	switch item.Type {
	case seymour.WorkTypeFeedSync:
		if err := h.handleFeedSync(ctx, item); err != nil {
			return nil, err
		}
		return nil, nil
	case WorkTypeNoop:
		return h.handleNoop(ctx, item)
	default:
		return nil, fmt.Errorf("unsupported work type %q", item.Type)
	}
}

func (h Handler) handleFeedSync(ctx context.Context, item seymour.WorkItem) error {
	// The queue key is the feed ID, so load the shared feed before fetching its contents.
	feed, err := h.feeds.Feed(ctx, item.Key)
	if err != nil {
		return fmt.Errorf("load feed %q for sync: %w", item.Key, err)
	}
	parsedFeed, entries, err := sync.Feed(ctx, feed.ID, feed.URL)
	if err != nil {
		return fmt.Errorf("sync feed %q: %w", feed.ID, err)
	}

	// Persist entries and metadata before reporting successful work completion.
	if err := h.feeds.InsertEntries(ctx, entries); err != nil {
		return fmt.Errorf("store entries for feed %q: %w", feed.ID, err)
	}
	if parsedFeed.Title != nil && parsedFeed.Description != nil {
		if err := h.feeds.UpdateFeed(ctx, feed.ID, seymour.UpdateFeedArgs{
			Title:       *parsedFeed.Title,
			Description: *parsedFeed.Description,
			LastSynced:  time.Now(),
		}); err != nil {
			return fmt.Errorf("update metadata for feed %q: %w", feed.ID, err)
		}
	}

	return nil
}
