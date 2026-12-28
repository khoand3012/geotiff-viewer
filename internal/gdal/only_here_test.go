package gdal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
	"testing"
)

// Only this package may run a program, so that no other code can build a GDAL
// command. Tests too: they use gdaltest, which the program itself must not use.
func TestOnlyHere(t *testing.T) {
	seen := map[string]bool{} // the folders with a Go file
	root := os.DirFS("../..")
	err := fs.WalkDir(root, ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			// These have no code of the program. data/ is of the owner.
			switch {
			case file == "web", file == "data", file == "docs", file != "." && strings.HasPrefix(entry.Name(), "."):
				return fs.SkipDir
			}
			return nil
		}
		if path.Ext(file) != ".go" {
			return nil
		}
		seen[path.Dir(file)] = true
		source, err := fs.ReadFile(root, file)
		if err != nil {
			return err
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, source, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range parsed.Imports {
			name, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if name == "os/exec" && !strings.HasPrefix(file, "internal/gdal/") {
				t.Errorf("%s imports os/exec: only internal/gdal may run a program", file)
			}
			if name == "geotiff-viewer/internal/gdal/gdaltest" && !strings.HasPrefix(file, "internal/gdal/") &&
				!strings.HasSuffix(file, "_test.go") {
				t.Errorf("%s imports gdaltest: it is only for tests", file)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// A wrong root would pass without a look at the code.
	for _, dir := range []string{"internal/raster", "cmd/server"} {
		if !seen[dir] {
			t.Errorf("no Go file found in %s", dir)
		}
	}
}
