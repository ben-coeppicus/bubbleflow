// Command reqmap writes the map from source file to requirement.
//
// Every requirement the code implements is cited by its id in a comment above
// the code that implements it, and by the test that checks it. This command
// reads those citations and writes the reverse index:
//
//	go run ./internal/reqmap            # print the map
//	go run ./internal/reqmap --write    # rewrite docs/requirements/map.md
//
// The map is what makes the specification and the code checkable against each
// other: a requirement with no citation is either not implemented yet, or it
// is implemented without saying so.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// The packages the map covers.
var packages = []string{"model", "engine", "render", "panels", "tea"}

// mapPath is where the map lives.
const mapPath = "docs/requirements/map.md"

// requirement finds a requirement id in a comment.
var requirement = regexp.MustCompile(`REQ-[A-Z]+-[0-9]+[a-z]?`)

func main() {
	write := flag.Bool("write", false, "rewrite "+mapPath)
	flag.Parse()

	mapPathAbs, err := filepath.Abs(mapPath)
	if err != nil {
		fail("%v", err)
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(mapPathAbs)))

	text, err := build(root)
	if err != nil {
		fail("%v", err)
	}

	if !*write {
		fmt.Print(text)
		return
	}

	if err := os.WriteFile(mapPathAbs, []byte(text), 0o600); err != nil {
		fail("%v", err)
	}
	fmt.Printf("reqmap: wrote %s\n", mapPath)
}

// build returns the map as markdown.
func build(root string) (string, error) {
	implementation, verification, err := scan(root)
	if err != nil {
		return "", err
	}

	cited := map[string]bool{}
	for _, file := range append(implementation, verification...) {
		for _, req := range file.requirements {
			cited[req] = true
		}
	}

	existing, err := requirements(root)
	if err != nil {
		return "", err
	}

	var uncited []string
	for _, req := range existing {
		if !cited[req] {
			uncited = append(uncited, req)
		}
	}
	sort.Strings(uncited)

	var b strings.Builder

	b.WriteString("# The map from source file to requirement\n\n")
	b.WriteString("Every requirement the code implements is cited by its id in a comment\n")
	b.WriteString("above the code that implements it, and by the test that checks it. This\n")
	b.WriteString("table is the reverse index: which file answers which requirement.\n\n")
	b.WriteString("It is generated. Rewrite it with:\n\n")
	b.WriteString("```sh\ngo run ./internal/reqmap --write\n```\n\n")

	b.WriteString("## The implementation\n\n")
	b.WriteString("| Source file | Requirements |\n| --- | --- |\n")
	for _, file := range implementation {
		fmt.Fprintf(&b, "| `%s` | %s |\n", file.name, list(file.requirements))
	}

	b.WriteString("\n## The tests\n\n")
	b.WriteString("| Test file | Requirements |\n| --- | --- |\n")
	for _, file := range verification {
		fmt.Fprintf(&b, "| `%s` | %s |\n", file.name, list(file.requirements))
	}

	b.WriteString("\n## Requirements with no citation\n\n")
	if len(uncited) == 0 {
		b.WriteString("None: every requirement is cited.\n")
		return b.String(), nil
	}

	b.WriteString("| Requirement |\n| --- |\n")
	for _, req := range uncited {
		fmt.Fprintf(&b, "| `%s` |\n", req)
	}
	b.WriteString("\nA requirement with no citation is either not implemented yet, or it is\n")
	b.WriteString("implemented without saying so. Both are worth fixing: the citation is\n")
	b.WriteString("what makes the specification and the code checkable against each other.\n")

	return b.String(), nil
}

// file is one source file and the requirements it cites.
type file struct {
	name         string
	requirements []string
}

// scan reads the packages and returns the files that cite requirements, split
// into the implementation and the tests.
func scan(root string) (implementation, verification []file, err error) {
	for _, pkg := range packages {
		dir := filepath.Join(root, pkg)
		entries, err := os.ReadDir(dir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, nil, err
		}

		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") {
				continue
			}

			content, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				return nil, nil, err
			}

			reqs := requirementsIn(string(content))
			if len(reqs) == 0 {
				continue
			}

			f := file{name: filepath.Join(pkg, name), requirements: reqs}
			if strings.HasSuffix(name, "_test.go") {
				verification = append(verification, f)
				continue
			}
			implementation = append(implementation, f)
		}
	}

	return implementation, verification, nil
}

// requirements returns every requirement id the requirement documents mention.
func requirements(root string) ([]string, error) {
	dir := filepath.Join(root, "docs", "requirements")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	var all []string

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		for _, req := range requirementsIn(string(content)) {
			if seen[req] {
				continue
			}
			seen[req] = true
			all = append(all, req)
		}
	}

	sort.Strings(all)
	return all, nil
}

// requirementsIn returns the requirement ids in the text, sorted and unique.
func requirementsIn(text string) []string {
	seen := map[string]bool{}
	var all []string

	for _, match := range requirement.FindAllString(text, -1) {
		if seen[match] {
			continue
		}
		seen[match] = true
		all = append(all, match)
	}

	sort.Strings(all)
	return all
}

// list formats the requirement ids for a table cell.
func list(reqs []string) string {
	if len(reqs) == 0 {
		return "—"
	}
	quoted := make([]string, len(reqs))
	for i, req := range reqs {
		quoted[i] = "`" + req + "`"
	}
	slices.Sort(quoted)
	return strings.Join(quoted, ", ")
}

// fail reports the error and stops.
func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "reqmap: "+format+"\n", args...)
	os.Exit(1)
}
