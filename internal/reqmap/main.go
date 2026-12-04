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

// The internal packages that implement requirements of their own.
//
// The test harness and the transcript machinery implement the requirements
// about recordings, so they belong in the map too.
var internalPackages = []string{
	"internal/testutil",
	"internal/transcript",
	"internal/demo",
	"internal/flowfile",
}

// The non-Go files that implement requirements.
//
// Not every requirement is implemented in Go: the CI workflows implement the
// requirements about CI, the task file implements the ones about the
// recordings, the manifest implements the ones about the tape suite, and the
// API-stability policy implements the ones about versioning.
var extraSources = []string{
	".github/workflows/ci.yml",
	".github/workflows/tapes.yml",
	"Taskfile.yaml",
	"tapes/manifest.md",
	"docs/design/api-stability.md",
	"docs/design/architecture.md",
	"docs/recordings.md",
}

// The map itself is not a source of requirements: it mentions every id it
// knows about, including the ones that no longer exist.
const mapFile = "map.md"

// mapPath is where the map lives.
const mapPath = "docs/requirements/map.md"

// requirement finds a requirement id in a comment.
var requirement = regexp.MustCompile(`REQ-[A-Z]+-[0-9]+[a-z]?`)

// level finds a requirement's level in the requirement documents.
//
// The level may be an apostrophe — "Won't" — so the word is matched loosely.
var level = regexp.MustCompile(`\| \*\*Level\*\* \| ([\w']+) \|`)

// nonGoalLevel is the level of a requirement that says what the library shall
// *not* do. Such a requirement has nothing to point at in the code.
const nonGoalLevel = "Won't"

func main() {
	write := flag.Bool("write", false, "rewrite "+mapPath)
	check := flag.Bool("check", false, "fail if "+mapPath+" is out of date")
	flag.Parse()

	if *write && *check {
		fail("choose either --write or --check, not both")
	}

	mapPathAbs, err := filepath.Abs(mapPath)
	if err != nil {
		fail("%v", err)
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(mapPathAbs)))

	text, err := build(root)
	if err != nil {
		fail("%v", err)
	}

	switch {
	case *write:
		if err := os.WriteFile(mapPathAbs, []byte(text), 0o600); err != nil {
			fail("%v", err)
		}
		fmt.Printf("reqmap: wrote %s\n", mapPath)
	case *check:
		current, err := os.ReadFile(mapPathAbs)
		if err != nil {
			fail("%v", err)
		}
		if string(current) != text {
			fmt.Printf("reqmap: %s is out of date.\n", mapPath)
			fmt.Println("reqmap: run `go run ./internal/reqmap --write` and commit the result.")
			os.Exit(1)
		}
		fmt.Printf("reqmap: %s is up to date\n", mapPath)
	default:
		fmt.Print(text)
	}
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

	existing, levels, err := requirements(root)
	if err != nil {
		return "", err
	}

	// The non-goals are never cited: a requirement that says the library
	// shall *not* do something has nothing to point at.
	var uncited, nonGoals []string
	for _, req := range existing {
		if nonGoal(req, levels[req]) {
			nonGoals = append(nonGoals, req)
			continue
		}
		if !cited[req] {
			uncited = append(uncited, req)
		}
	}
	sort.Strings(uncited)
	sort.Strings(nonGoals)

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

	b.WriteString("\n## The non-goals\n\n")
	if len(nonGoals) == 0 {
		b.WriteString("None.\n")
		return b.String(), nil
	}

	b.WriteString("These requirements say what the library shall *not* do, so they are\n")
	b.WriteString("never cited in the code. They are listed here so that their absence\n")
	b.WriteString("from the map above is not mistaken for a gap.\n\n")
	b.WriteString("| Requirement |\n| --- |\n")
	for _, req := range nonGoals {
		fmt.Fprintf(&b, "| `%s` |\n", req)
	}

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
	for _, pkg := range append(append([]string{}, packages...), internalPackages...) {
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

	// The requirements that are implemented outside the Go packages: the CI
	// workflows, the task file, the manifest and the API policy.
	for _, name := range extraSources {
		content, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, nil, err
		}

		reqs := requirementsIn(string(content))
		if len(reqs) == 0 {
			continue
		}
		implementation = append(implementation, file{name: name, requirements: reqs})
	}

	return implementation, verification, nil
}

// requirements returns every requirement id the requirement documents mention,
// and the level each one is written at.
func requirements(root string) ([]string, map[string]string, error) {
	dir := filepath.Join(root, "docs", "requirements")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}

	seen := map[string]bool{}
	levels := map[string]string{}
	var all []string

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		// The map is generated from this list, so it must not be a part of
		// it: it mentions ids that no requirement has any more.
		if entry.Name() == mapFile {
			continue
		}
		content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, nil, err
		}
		text := string(content)
		for _, req := range requirementsIn(text) {
			if seen[req] {
				continue
			}
			seen[req] = true
			all = append(all, req)
			levels[req] = levelOf(text, req)
		}
	}

	sort.Strings(all)
	return all, levels, nil
}

// levelOf returns the level a requirement is written at, or the empty string
// when it cannot be found.
func levelOf(text, req string) string {
	// The requirement's own section runs from its heading to the next one.
	start := strings.Index(text, "### "+req+" ")
	if start < 0 {
		return ""
	}
	section := text[start:]
	if end := strings.Index(section[1:], "\n### "); end >= 0 {
		section = section[:end+1]
	}

	match := level.FindStringSubmatch(section)
	if match == nil {
		return ""
	}
	return match[1]
}

// nonGoal reports whether a requirement is one of the library's non-goals.
//
// A non-goal is either a requirement of the OUT batch — the explicit list of
// what the library shall not do — or a requirement written at the "Won't"
// level, which says the same thing in another batch.
func nonGoal(req, level string) bool {
	return strings.HasPrefix(req, "REQ-OUT-") || level == nonGoalLevel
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
