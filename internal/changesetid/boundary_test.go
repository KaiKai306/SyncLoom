package changesetid_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const upstreamModule = "github.com/go-json-experiment/json"

func TestDependencyIsolationFromCandidateSurfaces(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	var computeCallers []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(rel)
		if strings.HasPrefix(slash, "internal/changesetid/") {
			return nil
		}
		if filepath.Ext(path) == ".go" {
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, spec := range file.Imports {
				if strings.Contains(spec.Path.Value, upstreamModule) {
					t.Errorf("upstream import leaked into %s", slash)
				}
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if strings.Contains(string(data), "changesetid.Compute") {
				computeCallers = append(computeCallers, slash)
			}
			return nil
		}
		if strings.HasPrefix(slash, "schema/") || strings.HasPrefix(slash, "testdata/golden/") {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if strings.Contains(string(data), upstreamModule) || strings.Contains(string(data), "jsontext.") {
				t.Errorf("upstream contract detail leaked into %s", slash)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(computeCallers) == 0 {
		t.Log("planner/CLI has no changesetid.Compute caller; end-to-end integration is outside this scope")
	}
}
