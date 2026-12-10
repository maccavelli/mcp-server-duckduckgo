package media

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	mcp "github.com/maccavelli/go-mcp-lib/mcp"
	protocol "github.com/maccavelli/go-mcp-lib/protocol"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/registry"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/util"
)

const (
	mediaTypeImages = "images"
	mediaTypeVideos = "videos"
)

// SearchEngine defines the interface for engine searches.
type SearchEngine interface {
	ImageSearch(ctx context.Context, query string, maxResults int) ([]models.SearchResult, error)
	VideoSearch(ctx context.Context, query string, maxResults int) ([]models.SearchResult, error)
}

// MediaTool implements Tool for various media search types.
type MediaTool struct {
	Engine     SearchEngine
	Type       string
	SearchFunc func(context.Context, string, int) ([]models.SearchResult, error)
	Desc       string
}

func (t *MediaTool) Name() string {
	return fmt.Sprintf("search_%s", t.Type)
}

type MediaInput struct {
	util.UniversalBaseInput
	Query      string        `json:"query" jsonschema:"The search keywords"`
	MaxResults int           `json:"max_results,omitempty" jsonschema:"Maximum results to return (default 5). Low counts are faster and more token-efficient."`
	Format     models.Format `json:"format,omitempty" jsonschema:"Output format: 'json', 'markdown', or 'structured'."`
}

func (t *MediaTool) Register(s *mcp.Server) {
	if err := mcp.AddTool(s, &mcp.ToolRegistration{
		Name:        t.Name(),
		Title:       "Search " + t.Type,
		Description: t.Desc,
		InputSchema: util.MustSchema(util.SearchInputSchema[MediaInput]()),
		Annotations: util.OpenWorldAnnotations(),
	}, t.Handle); err != nil {
		panic(err)
	}
}

func (t *MediaTool) Handle(ctx context.Context, request *mcp.ToolRequest, input MediaInput) (*protocol.CallToolResult, *models.SearchResponse, error) {
	slog.Info("[BACKPLANE] [MediaTool] executing search action", "type", t.Type, "query", input.Query, "format", input.Format, "session_id", input.Session())
	input.Query = strings.TrimSpace(input.Query)
	if input.Query == "" {
		return nil, nil, fmt.Errorf("query must not be empty")
	}
	if input.MaxResults <= 0 {
		input.MaxResults = 5
	}
	if input.Format == "" {
		input.Format = models.Format(os.Getenv("DDG_DEFAULT_FORMAT"))
		if input.Format == "" {
			input.Format = models.FormatJSON
		}
	}
	if _, err := models.ParseFormat(string(input.Format)); err != nil {
		return nil, nil, err
	}

	results, err := t.SearchFunc(ctx, input.Query, input.MaxResults)
	if err != nil {
		return nil, nil, err
	}

	mediaResults := make([]models.SearchResult, 0, len(results))
	for _, r := range results {
		r.MediaURL = r.ImageURL
		if r.MediaURL == r.URL {
			r.MediaURL = ""
		}
		r.ThumbnailURL = r.Thumbnail
		mediaResults = append(mediaResults, r)
	}

	response := &models.SearchResponse{
		Summary:    fmt.Sprintf("Found %d %s results for '%s'", len(mediaResults), t.Type, input.Query),
		Query:      input.Query,
		SearchType: t.Type,
		Endpoint:   "DuckDuckGo",
		TotalCount: len(mediaResults),
		Results:    mediaResults,
	}
	if session := input.Session(); session != "" {
		response.SessionID = session
	}

	switch input.Format {
	case models.FormatMarkdown:
		return mcp.TextResult(response.ToMarkdown()), response, nil
	case models.FormatStructured:
		return &protocol.CallToolResult{ResultType: "complete", Content: []protocol.ContentBlock{}}, response, nil
	case models.FormatJSON:
		res, err := mcp.JSONResult(response)
		return res, response, err
	default:
		return nil, nil, fmt.Errorf("unhandled format %q", input.Format)
	}
}

// Register adds the media tools to the registry.
func Register(engine SearchEngine) {
	registry.Global.Register(&MediaTool{
		Engine:     engine,
		Type:       mediaTypeImages,
		SearchFunc: engine.ImageSearch,
		Desc:       "[DIRECTIVE: Visual Asset Retrieval] Image search across DuckDuckGo, Google Images, and Bing Images concurrently, deduplicated by image URL. Returns titles, page URLs, image URLs, and thumbnails; max_results is 1-50 (default 5). Keywords: images, pictures, graphics, photos, diagrams, visual, assets, layouts",
	})
	registry.Global.Register(&MediaTool{
		Engine:     engine,
		Type:       mediaTypeVideos,
		SearchFunc: engine.VideoSearch,
		Desc:       "[DIRECTIVE: Multimedia and Demonstration Retrieval] Video search across DuckDuckGo and Google concurrently. Returns titles, watch URLs, durations, and publishers; max_results is 1-50 (default 5). Keywords: videos, multimedia, tutorials, walkthroughs, movies, clips, streaming, media",
	})
}
