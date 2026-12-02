// Command apidiff checks the public API of the library against a committed
// baseline.
//
// The library follows semantic versioning: a breaking change to the public
// packages requires a major version (REQ-QUAL-060). This command is the gate
// that enforces it.
//
// The comparison is done by golang.org/x/exp/apidiff, which compares two
// *type-checked* packages and reports every difference it can see: a changed
// signature, a changed struct field, a changed constant value, a removed
// identifier. The gate is deliberately stronger than that: it fails on any
// change, so that every change to the public API is looked at by a human.
//
// The baseline is a commit: the tree it names is extracted and type-checked,
// and compared with the working tree.
//
//	go run ./internal/apidiff/cmd/apidiff --check   # what CI runs
//	go run ./internal/apidiff/cmd/apidiff --accept  # accept the current API
//
// # The workflow
//
// The baseline must name a commit that *contains* the API it describes, so
// the order is:
//
//	git commit -am "the change"                    # the API change
//	go run ./internal/apidiff/cmd/apidiff --accept  # record that commit
//	git commit -am "chore: accept the new baseline"
//
// The baseline file is internal/apidiff/baseline.txt.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/exp/apidiff"
	"golang.org/x/tools/go/packages"
)

// baselinePath is where the committed baseline lives, relative to the
// repository root.
const baselinePath = "internal/apidiff/baseline.txt"

// excludedDirs are the top-level directories that are not part of the public
// API: the command-line tools, the examples and the internal packages.
var excludedDirs = map[string]bool{
	"cmd":          true,
	"examples":     true,
	"internal":     true,
	"docs":         true,
	"tapes":        true,
	"testdata":     true,
	"testutil":     true,
	"node_modules": true,
}

func main() {
	check := flag.Bool("check", false, "fail if the public API has changed")
	accept := flag.Bool("accept", false, "accept the current API as the baseline")
	flag.Parse()

	if *check && *accept {
		fail("choose either --check or --accept, not both")
	}

	root, err := repoRoot()
	if err != nil {
		fail("%v", err)
	}

	switch {
	case *accept:
		if err := acceptBaseline(root); err != nil {
			fail("%v", err)
		}
	default:
		if err := checkAPI(root); err != nil {
			fail("%v", err)
		}
	}
}

// acceptBaseline records the current commit as the baseline.
func acceptBaseline(root string) error {
	if dirty, err := dirty(root); err != nil {
		return err
	} else if dirty {
		return fmt.Errorf("the working tree has uncommitted changes\n" +
			"the baseline must name a commit that contains the new API, so commit first and then run --accept again")
	}

	sha, err := git(root, "rev-parse", "HEAD")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Join(root, filepath.Dir(baselinePath)), 0o750); err != nil {
		return err
	}

	content := fmt.Sprintf(""+
		"# The baseline of the public API.\n"+
		"#\n"+
		"# The commit named below is the tree the public API is compared against.\n"+
		"# Update it with: go run ./internal/apidiff/cmd/apidiff --accept\n"+
		"commit %s\n", sha)

	if err := os.WriteFile(filepath.Join(root, baselinePath), []byte(content), 0o600); err != nil {
		return err
	}

	fmt.Printf("apidiff: the baseline is now %s\n", sha)
	return nil
}

// checkAPI compares the public API of the working tree with the baseline.
func checkAPI(root string) error {
	baseline, err := readBaseline(root)
	if err != nil {
		return err
	}

	baselineDir, cleanup, err := extractBaseline(root, baseline)
	if err != nil {
		return err
	}
	defer cleanup()

	oldModule, err := loadModule(baselineDir)
	if err != nil {
		return fmt.Errorf("the baseline tree: %w", err)
	}

	newModule, err := loadModule(root)
	if err != nil {
		return fmt.Errorf("the working tree: %w", err)
	}

	report := apidiff.ModuleChanges(oldModule, newModule)
	if len(report.Changes) == 0 {
		fmt.Println("apidiff: the public API has not changed")
		return nil
	}

	fmt.Println("apidiff: the public API has changed")

	var breaking, compatible []string
	for _, change := range report.Changes {
		if change.Compatible {
			compatible = append(compatible, change.Message)
			continue
		}
		breaking = append(breaking, change.Message)
	}

	if len(breaking) > 0 {
		fmt.Printf("\n%d breaking change(s):\n", len(breaking))
		for _, message := range breaking {
			fmt.Printf("  - %s\n", message)
		}
	}

	if len(compatible) > 0 {
		fmt.Printf("\n%d compatible change(s):\n", len(compatible))
		for _, message := range compatible {
			fmt.Printf("  - %s\n", message)
		}
	}

	fmt.Println("\napidiff: a breaking change needs a major version (REQ-QUAL-060).")
	fmt.Println("apidiff: if the change is intended, commit it and then run")
	fmt.Println("         `go run ./internal/apidiff/cmd/apidiff --accept`.")

	return fmt.Errorf("the public API has changed")
}

// readBaseline returns the commit the baseline names.
func readBaseline(root string) (string, error) {
	content, err := os.ReadFile(filepath.Join(root, baselinePath))
	if err != nil {
		return "", fmt.Errorf("%w\napidiff: run `go run ./internal/apidiff/cmd/apidiff --accept` to create the baseline", err)
	}

	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "commit "); ok {
			return strings.TrimSpace(rest), nil
		}
	}

	return "", fmt.Errorf("%s does not name a commit", baselinePath)
}

// extractBaseline writes the baseline commit's tree to a temporary directory.
//
// The tree keeps the module's own path, so the packages it holds have the
// same import paths as the working tree's — which is what lets apidiff
// compare them.
func extractBaseline(root, sha string) (string, func(), error) {
	dir, err := os.MkdirTemp("", "bubbleflow-apidiff-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { os.RemoveAll(dir) }

	archive := exec.Command("git", "-C", root, "archive", "--format=tar", sha)
	tar := exec.Command("tar", "-x", "-C", dir)

	pipe, err := archive.StdoutPipe()
	if err != nil {
		cleanup()
		return "", nil, err
	}
	tar.Stdin = pipe

	if err := archive.Start(); err != nil {
		cleanup()
		return "", nil, err
	}
	if err := tar.Start(); err != nil {
		cleanup()
		return "", nil, err
	}

	if err := tar.Wait(); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("extracting %s: %w", sha, err)
	}
	if err := archive.Wait(); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("reading %s from git: %w\n"+
			"the baseline commit must be in the history: fetch it, or accept a new baseline with --accept", sha, err)
	}

	return dir, cleanup, nil
}

// loadModule type-checks the public packages of the tree at dir and returns
// them as a module.
func loadModule(dir string) (*apidiff.Module, error) {
	names, err := publicPackages(dir)
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("no public packages in %s", dir)
	}

	patterns := make([]string, len(names))
	for i, name := range names {
		patterns[i] = "./" + name
	}

	config := &packages.Config{
		Dir: dir,
		Mode: packages.NeedName |
			packages.NeedTypes |
			packages.NeedSyntax |
			packages.NeedTypesInfo |
			packages.NeedDeps |
			packages.NeedImports |
			packages.NeedModule,
	}

	loaded, err := packages.Load(config, patterns...)
	if err != nil {
		return nil, err
	}

	module := &apidiff.Module{}
	for _, pkg := range loaded {
		if pkg.Types == nil {
			return nil, fmt.Errorf("could not type-check %s: %v", pkg.PkgPath, pkg.Errors)
		}
		if pkg.Module != nil && module.Path == "" {
			module.Path = pkg.Module.Path
		}
		module.Packages = append(module.Packages, pkg.Types)
	}

	sort.Slice(module.Packages, func(i, j int) bool {
		return module.Packages[i].Path() < module.Packages[j].Path()
	})

	return module, nil
}

// publicPackages returns the names of the tree's public packages.
//
// A public package is a top-level directory with Go files in it, apart from
// the command-line tools, the examples and the internal packages.
func publicPackages(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var names []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			continue
		}
		if excludedDirs[name] {
			continue
		}
		if !hasGoFiles(filepath.Join(dir, name)) {
			continue
		}
		names = append(names, name)
	}

	sort.Strings(names)
	return names, nil
}

// hasGoFiles reports whether the directory holds Go files.
func hasGoFiles(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") {
			return true
		}
	}
	return false
}

// repoRoot returns the root of the module, found by walking up from the
// working directory.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod above the working directory; run the command from inside the module")
		}
		dir = parent
	}
}

// dirty reports whether the working tree has uncommitted changes.
func dirty(root string) (bool, error) {
	out, err := git(root, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

// git runs a git command in the repository and returns its output.
func git(root string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		var stderr string
		if exitErr, ok := err.(*exec.ExitError); ok {
			stderr = strings.TrimSpace(string(exitErr.Stderr))
		}
		if stderr != "" {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), stderr)
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// fail reports the error and stops.
func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "apidiff: "+format+"\n", args...)
	os.Exit(1)
}
