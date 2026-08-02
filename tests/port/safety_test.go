package port_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoSourcesHaveNoUnsafeOrRuntimeEscapeHatches(t *testing.T) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test source")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(currentFile), "..", ".."))
	for _, directory := range []string{filepath.Join(root, "tinycolor"), filepath.Join(root, "cmd", "tinycolor")} {
		err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, imported := range file.Imports {
				name, err := strconv.Unquote(imported.Path.Value)
				if err != nil {
					return err
				}
				switch name {
				case "unsafe", "C", "os/exec", "plugin", "syscall":
					t.Errorf("%s imports forbidden package %q", path, name)
				}
				lower := strings.ToLower(name)
				for _, forbidden := range []string{"javascript", "node", "deno", "goja", "otto"} {
					if strings.Contains(lower, forbidden) {
						t.Errorf("%s imports forbidden runtime package %q", path, name)
					}
				}
			}
			contents, err := fs.ReadFile(os.DirFS(root), filepath.ToSlash(strings.TrimPrefix(path, root+string(filepath.Separator))))
			if err != nil {
				return err
			}
			lowerSource := strings.ToLower(string(contents))
			for _, forbidden := range []string{"tests/original-bridge", ".mjs", ".cjs", ".js\"", "deno.command", "node:child_process"} {
				if strings.Contains(lowerSource, forbidden) {
					t.Errorf("%s invokes or references forbidden test-only tooling %q", path, forbidden)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
