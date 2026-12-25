package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Pins of docs/decisions/0019-MADR-move-fleet-to-magictools-and-adopt-go-mcp-lib-v0-2-0.md
// (rows G1 to G4, G7, F1 to F3, F5, D1 to D3, W1); wantFleet and wantCore are
// raised by docs/decisions/0021-MADR-raise-go-mcp-lib-to-v0-2-1-and-fleet-to-v0-3-0.md.
const (
	wantGoVersion = "1.27.5"
	fleetModule   = "github.com/maccavelli/mcp-server-magictools/fleet"
	wantFleet     = "v0.3.0"
	coreModule    = "github.com/maccavelli/go-mcp-lib"
	wantCore      = "v0.2.1"
	xNetModule    = "golang.org/x/net"
	xNetFloor     = "v0.64.0"
	ownModulePfx  = "github.com/maccavelli/"
)

// retiredFleetPath is the fleet module go-mcp-lib removed. It is built by
// concatenation so that this file holds no literal of it and the walks below
// cannot match themselves (row F1).
const retiredFleetPath = coreModule + "/fleet"

// pseudoVersion matches a Go module pseudo-version in its three forms
// (vX.0.0-TS-HASH, vX.Y.Z-pre.0.TS-HASH, vX.Y.Z-0.TS-HASH).
var pseudoVersion = regexp.MustCompile(`^v[0-9]+\.(0\.0-|[0-9]+\.[0-9]+-([^+]*\.)?0\.)[0-9]{14}-[0-9a-f]{12}(\+[0-9A-Za-z-]+)?$`)

var semver = regexp.MustCompile(`^v([0-9]+)\.([0-9]+)\.([0-9]+)$`)

type modRequire struct {
	path    string
	version string
}

type modFile struct {
	goVersions []string
	toolchains []string
	requires   []modRequire
	replaces   []string
}

// parseGoMod reads the directives this test pins from go.mod text.
func parseGoMod(text string) modFile {
	var mf modFile
	block := ""
	for raw := range strings.SplitSeq(text, "\n") {
		line := raw
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if block != "" {
			if fields[0] == ")" {
				block = ""
				continue
			}
			mf.add(block, fields)
			continue
		}
		if len(fields) == 2 && fields[1] == "(" {
			block = fields[0]
			continue
		}
		mf.add(fields[0], fields[1:])
	}
	return mf
}

func (mf *modFile) add(verb string, args []string) {
	switch verb {
	case "go":
		mf.goVersions = append(mf.goVersions, strings.Join(args, " "))
	case "toolchain":
		mf.toolchains = append(mf.toolchains, strings.Join(args, " "))
	case "require":
		if len(args) >= 2 {
			mf.requires = append(mf.requires, modRequire{path: args[0], version: args[1]})
		}
	case "replace":
		mf.replaces = append(mf.replaces, strings.Join(args, " "))
	}
}

func (mf modFile) versionOf(path string) []string {
	var out []string
	for _, r := range mf.requires {
		if r.path == path {
			out = append(out, r.version)
		}
	}
	return out
}

func semverAtLeast(t *testing.T, got, floor string) bool {
	t.Helper()
	g, f := semver.FindStringSubmatch(got), semver.FindStringSubmatch(floor)
	if g == nil || f == nil {
		t.Fatalf("not a release version: %q or %q", got, floor)
	}
	for i := 1; i <= 3; i++ {
		gi, _ := strconv.Atoi(g[i])
		fi, _ := strconv.Atoi(f[i])
		if gi != fi {
			return gi > fi
		}
	}
	return true
}

func readGoMod(t *testing.T) (modFile, string) {
	t.Helper()
	text := string(mustRead(t, filepath.Join(moduleRoot(t), "go.mod")))
	return parseGoMod(text), text
}

func TestModulePins(t *testing.T) {
	root := moduleRoot(t)
	mf, modText := readGoMod(t)

	t.Run("go_directive", func(t *testing.T) {
		if len(mf.goVersions) != 1 || mf.goVersions[0] != wantGoVersion {
			t.Errorf("go directives = %q, want exactly one go %s", mf.goVersions, wantGoVersion)
		}
	})
	t.Run("no_toolchain_line", func(t *testing.T) {
		if len(mf.toolchains) != 0 {
			t.Errorf("toolchain directives = %q, want none", mf.toolchains)
		}
	})
	t.Run("makefile_mod_version", func(t *testing.T) {
		first, _, _ := strings.Cut(string(mustRead(t, filepath.Join(root, "Makefile"))), "\n")
		first = strings.TrimRight(first, "\r")
		if len(mf.goVersions) != 1 {
			t.Fatalf("go directives = %q, want exactly one", mf.goVersions)
		}
		if want := "MOD_VERSION := " + mf.goVersions[0]; first != want {
			t.Errorf("Makefile line 1 = %q, want %q", first, want)
		}
	})
	t.Run("x_net_floor", func(t *testing.T) {
		got := mf.versionOf(xNetModule)
		if len(got) != 1 {
			t.Fatalf("%s required %d times: %q", xNetModule, len(got), got)
		}
		if !semverAtLeast(t, got[0], xNetFloor) {
			t.Errorf("%s %s, want %s or higher", xNetModule, got[0], xNetFloor)
		}
	})
	t.Run("fleet_module", func(t *testing.T) {
		if got := mf.versionOf(fleetModule); len(got) != 1 || got[0] != wantFleet {
			t.Errorf("%s required at %q, want %s", fleetModule, got, wantFleet)
		}
		sumText := string(mustRead(t, filepath.Join(root, "go.sum")))
		for name, text := range map[string]string{"go.mod": modText, "go.sum": sumText} {
			if strings.Contains(text, retiredFleetPath) {
				t.Errorf("%s names the retired fleet module %s", name, retiredFleetPath)
			}
		}
	})
	t.Run("no_replace", func(t *testing.T) {
		if len(mf.replaces) != 0 {
			t.Errorf("replace directives = %q, want none", mf.replaces)
		}
		for _, r := range mf.requires {
			if strings.HasPrefix(r.path, ownModulePfx) && pseudoVersion.MatchString(r.version) {
				t.Errorf("%s is required at pseudo-version %s", r.path, r.version)
			}
		}
	})
	t.Run("core_module", func(t *testing.T) {
		if got := mf.versionOf(coreModule); len(got) != 1 || got[0] != wantCore {
			t.Errorf("%s required at %q, want %s", coreModule, got, wantCore)
		}
	})
}

// walkTree calls fn with the slash-form path, relative to the module root, of
// every regular file whose name ends in ext. It skips dist, .git and every
// testdata directory (row W1: paths are compared in slash form).
func walkTree(t *testing.T, root, ext string, fn func(rel string, data []byte)) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "dist" || rel == ".git" || d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !strings.HasSuffix(rel, ext) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fn(rel, data)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
}

// isRecord reports whether a slash-form path is a decision record or a report,
// whose history may name retired paths.
func isRecord(rel string) bool {
	return strings.HasPrefix(rel, "docs/decisions/") || strings.HasPrefix(rel, "docs/reports/")
}

func TestNoRetiredFleetPath(t *testing.T) {
	root := moduleRoot(t)
	t.Run("go_sources", func(t *testing.T) {
		walkTree(t, root, ".go", func(rel string, data []byte) {
			if strings.Contains(string(data), retiredFleetPath) {
				t.Errorf("%s names the retired fleet module %s", rel, retiredFleetPath)
			}
		})
	})
	t.Run("guides", func(t *testing.T) {
		walkTree(t, root, ".md", func(rel string, data []byte) {
			if !isRecord(rel) && strings.Contains(string(data), retiredFleetPath) {
				t.Errorf("%s names the retired fleet module %s", rel, retiredFleetPath)
			}
		})
	})
}

func TestGuidesAgreeWithModule(t *testing.T) {
	root := moduleRoot(t)
	t.Run("developing_go_line", func(t *testing.T) {
		mf, _ := readGoMod(t)
		if len(mf.goVersions) != 1 {
			t.Fatalf("go directives = %q, want exactly one", mf.goVersions)
		}
		text := string(mustRead(t, filepath.Join(root, "docs", "guides", "developing.md")))
		if want := "`go " + mf.goVersions[0] + "`"; !strings.Contains(text, want) {
			t.Errorf("docs/guides/developing.md does not name %s", want)
		}
		if strings.Contains(text, "toolchain go1.") {
			t.Error("docs/guides/developing.md names a toolchain go1. line; go.mod has none")
		}
	})
	t.Run("orchestrator_owned", func(t *testing.T) {
		text := string(mustRead(t, filepath.Join(root, "docs", "guides", "connecting-a-client.md")))
		if !strings.Contains(text, "orchestrator.Owned()") {
			t.Error("docs/guides/connecting-a-client.md does not name orchestrator.Owned()")
		}
		walkTree(t, root, ".md", func(rel string, data []byte) {
			if !isRecord(rel) && strings.Contains(string(data), "IsOrchestratorOwned") {
				t.Errorf("%s names IsOrchestratorOwned, which the module no longer has", rel)
			}
		})
	})
}
