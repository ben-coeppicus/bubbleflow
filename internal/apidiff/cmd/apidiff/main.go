// Command apidiff checks the public API of the library against a committed
// baseline.
//
// The library follows semantic versioning: a breaking change to `core` or
// `render` requires a major version (REQ-QUAL-060). This command is the
// gate that enforces it.
//
// It writes the API of the packages to a file, and compares that file with
// the committed baseline:
//
//	go run ./internal/apidiff/cmd/apidiff          # write the baseline
//	go run ./internal/apidiff/cmd/apidiff --check  # fail if it has changed
//
// The baseline is a text file of the exported declarations, sorted, so that
// the diff is readable in a pull request.
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The packages whose API is committed. These are the ones a host depends on.
var packages = []string{
	"core",
	"render",
	"tea",
	"panels",
}

// baselinePath is where the committed API lives.
const baselinePath = "internal/apidiff/api.txt"

func main() {
	check := flag.Bool("check", false, "fail if the API has changed")
	flag.Parse()

	current, err := api()
	if err != nil {
		fmt.Fprintln(os.Stderr, "apidiff:", err)
		os.Exit(1)
	}

	if !*check {
		if err := os.MkdirAll(filepath.Dir(baselinePath), 0o750); err != nil {
			fmt.Fprintln(os.Stderr, "apidiff:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(baselinePath, []byte(current), 0o600); err != nil {
			fmt.Fprintln(os.Stderr, "apidiff:", err)
			os.Exit(1)
		}
		fmt.Printf("apidiff: wrote %s\n", baselinePath)
		return
	}

	committed, err := os.ReadFile(baselinePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "apidiff: %v\n", err)
		fmt.Fprintln(os.Stderr, "apidiff: run `go run ./internal/apidiff/cmd/apidiff` to create the baseline")
		os.Exit(1)
	}

	if string(committed) == current {
		fmt.Println("apidiff: the public API has not changed")
		return
	}

	fmt.Println("apidiff: the public API has changed")
	fmt.Println(diff(string(committed), current))
	fmt.Println("apidiff: a breaking change needs a major version (REQ-QUAL-060).")
	fmt.Println("apidiff: if the change is intended, run `go run ./internal/apidiff/cmd/apidiff`.")
	os.Exit(1)
}

// api returns the exported API of the packages, as a sorted list of
// declarations.
func api() (string, error) {
	var lines []string

	// The command runs from the repository root, so the packages are
	// siblings of internal/.
	root := "."

	for _, pkg := range packages {
		dir := filepath.Join(root, pkg)
		if _, err := os.Stat(dir); err != nil {
			// The package may not exist in this checkout.
			continue
		}

		decls, err := packageAPI(dir)
		if err != nil {
			return "", err
		}
		for _, decl := range decls {
			lines = append(lines, pkg+"."+decl)
		}
	}

	sort.Strings(lines)
	return strings.Join(lines, "\n") + "\n", nil
}

// packageAPI returns the exported declarations of a package.
func packageAPI(dir string) ([]string, error) {
	fset := token.NewFileSet()

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var decls []string

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") {
			continue
		}
		// A test file is not part of the public API.
		if strings.HasSuffix(name, "_test.go") {
			continue
		}

		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			return nil, err
		}

		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				if d.Recv != nil && len(d.Recv.List) > 0 {
					// A method: it is named after its receiver.
					recv := receiverName(d.Recv.List[0].Type)
					if recv == "" {
						continue
					}
					decls = append(decls, fmt.Sprintf("(%s).%s", recv, d.Name.Name))
					continue
				}
				decls = append(decls, "func "+d.Name.Name)

			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if !s.Name.IsExported() {
							continue
						}
						decls = append(decls, "type "+s.Name.Name)

					case *ast.ValueSpec:
						for _, name := range s.Names {
							if !name.IsExported() {
								continue
							}
							decls = append(decls, "var/const "+name.Name)
						}
					}
				}
			}
		}
	}

	return decls, nil
}

// receiverName returns the name of a method's receiver type.
func receiverName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return receiverName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return receiverName(t.X)
	case *ast.IndexListExpr:
		return receiverName(t.X)
	}
	return ""
}

// diff returns a readable diff of two API listings.
func diff(old, new string) string {
	oldLines := strings.Split(strings.TrimSpace(old), "\n")
	newLines := strings.Split(strings.TrimSpace(new), "\n")

	oldSet := make(map[string]bool, len(oldLines))
	for _, line := range oldLines {
		oldSet[line] = true
	}
	newSet := make(map[string]bool, len(newLines))
	for _, line := range newLines {
		newSet[line] = true
	}

	var b strings.Builder

	for _, line := range oldLines {
		if !newSet[line] {
			fmt.Fprintf(&b, "- %s\n", line)
		}
	}
	for _, line := range newLines {
		if !oldSet[line] {
			fmt.Fprintf(&b, "+ %s\n", line)
		}
	}

	return b.String()
}
