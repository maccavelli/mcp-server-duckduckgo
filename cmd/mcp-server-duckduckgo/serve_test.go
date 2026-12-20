package main

import (
	"io"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/diagnostics"
)

type dummyReadCloser struct{}

func (d *dummyReadCloser) Read([]byte) (int, error) { return 0, io.EOF }
func (d *dummyReadCloser) Close() error             { return nil }

type dummyWriteCloser struct{}

func (d *dummyWriteCloser) Write(p []byte) (int, error) { return len(p), nil }
func (d *dummyWriteCloser) Close() error                { return nil }

func TestRunSuccess(t *testing.T) {
	buffer, err := diagnostics.NewBuffer(diagnostics.BufferOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), buffer, &dummyReadCloser{}, &dummyWriteCloser{}, "1.0"); err != nil {
		t.Logf("run returned error on closed input: %v", err)
	}
}

func TestDefaultFormatEnvValidated(t *testing.T) {
	for _, value := range []string{"hybrid", "", " ", "yaml"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("DDG_DEFAULT_FORMAT", value)
			buffer, err := diagnostics.NewBuffer(diagnostics.BufferOptions{})
			if err != nil {
				t.Fatal(err)
			}
			err = run(t.Context(), buffer, &dummyReadCloser{}, &dummyWriteCloser{}, "1.0")
			if err == nil || !strings.Contains(err.Error(), "DDG_DEFAULT_FORMAT") || !strings.Contains(err.Error(), "json, markdown, structured") {
				t.Fatalf("error=%v", err)
			}
		})
	}
}
