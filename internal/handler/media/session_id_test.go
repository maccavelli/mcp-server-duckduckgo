package media

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/models"
	"github.com/maccavelli/mcp-server-duckduckgo/internal/util"
)

func mediaSessionTool(kind string) *MediaTool {
	engine := &mockMediaEngine{}
	if kind == "videos" {
		return &MediaTool{Engine: engine, Type: "videos", SearchFunc: engine.VideoSearch, Desc: "test"}
	}
	return &MediaTool{Engine: engine, Type: "images", SearchFunc: engine.ImageSearch, Desc: "test"}
}

func TestMediaSessionIDEchoed(t *testing.T) {
	id := "corr-17"
	for _, kind := range []string{"images", "videos"} {
		t.Run(kind, func(t *testing.T) {
			tool := mediaSessionTool(kind)
			_, response, err := tool.Handle(context.Background(), nil, MediaInput{
				UniversalBaseInput: util.UniversalBaseInput{SessionID: &id},
				Query:              "golang",
				Format:             models.FormatJSON,
			})
			if err != nil {
				t.Fatal(err)
			}
			body, err := json.Marshal(response)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), `"session_id":"corr-17"`) {
				t.Fatalf("body %s", body)
			}
		})
	}
}

func TestMediaSessionIDLogged(t *testing.T) {
	id := "corr-17"
	for _, kind := range []string{"images", "videos"} {
		t.Run(kind, func(t *testing.T) {
			var buf bytes.Buffer
			prev := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
			t.Cleanup(func() { slog.SetDefault(prev) })

			tool := mediaSessionTool(kind)
			_, _, err := tool.Handle(context.Background(), nil, MediaInput{
				UniversalBaseInput: util.UniversalBaseInput{SessionID: &id},
				Query:              "golang",
				Format:             models.FormatJSON,
			})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(buf.String(), "corr-17") {
				t.Fatalf("log %q", buf.String())
			}
		})
	}
}

func TestMediaSessionIDAbsent(t *testing.T) {
	empty := ""
	for _, kind := range []string{"images", "videos"} {
		tool := mediaSessionTool(kind)
		for _, tc := range []struct {
			name  string
			input MediaInput
		}{
			{name: "omitted", input: MediaInput{Query: "golang", Format: models.FormatJSON}},
			{name: "empty", input: MediaInput{UniversalBaseInput: util.UniversalBaseInput{SessionID: &empty}, Query: "golang", Format: models.FormatJSON}},
		} {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				_, response, err := tool.Handle(context.Background(), nil, tc.input)
				if err != nil {
					t.Fatal(err)
				}
				body, err := json.Marshal(response)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(body), "session_id") {
					t.Fatalf("body %s", body)
				}
			})
		}
	}
}
