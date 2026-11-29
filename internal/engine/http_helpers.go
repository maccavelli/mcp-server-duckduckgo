package engine

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

const (
	providerBingImages   = "Bing Images"
	providerGoogleImages = "Google Images"
	htmlTagArticle       = "article"
)

func closeResponseBody(body io.Closer) {
	if body == nil {
		return
	}
	if err := body.Close(); err != nil {
		slog.Debug("failed to close response body", "error", err)
	}
}

// retryDelay returns the wait before the next attempt: the server's
// Retry-After (delta-seconds form) when present, else the backoff. The
// wait is capped at the context's remaining deadline so a hostile or
// mistaken header cannot outlive the request budget.
func retryDelay(ctx context.Context, header http.Header, backoff time.Duration) time.Duration {
	wait := backoff
	if v := header.Get("Retry-After"); v != "" {
		if secs, err := strconv.Atoi(v); err == nil && secs >= 0 {
			wait = time.Duration(secs) * time.Second
		}
	}
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < wait {
			wait = remaining
		}
	}
	if wait < 0 {
		wait = 0
	}
	return wait
}
