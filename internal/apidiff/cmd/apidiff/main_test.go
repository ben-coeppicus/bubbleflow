package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/exp/apidiff"
)

// module writes a small module with one public package, and returns its
// directory.
func module(t *testing.T, source string) string {
	t.Helper()

	dir := t.TempDir()

	write(t, filepath.Join(dir, "go.mod"), "module example.com/thing\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "thing", "thing.go"), source)

	return dir
}

// write writes a file, creating its directory.
func write(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// changes compares two module directories and returns the report.
func changes(t *testing.T, oldDir, newDir string) apidiff.Report {
	t.Helper()

	oldModule, err := loadModule(oldDir)
	if err != nil {
		t.Fatalf("the old module: %v", err)
	}

	newModule, err := loadModule(newDir)
	if err != nil {
		t.Fatalf("the new module: %v", err)
	}

	return apidiff.ModuleChanges(oldModule, newModule)
}

// The old gate recorded declaration names only, so it missed a changed
// signature, a changed struct field and a changed constant value. Each of
// these has to be reported.
func TestTheGateSeesMoreThanTheNames(t *testing.T) {
	cases := []struct {
		name string
		old  string
		new  string
		want string
	}{
		{
			name: "a changed signature",
			old:  "package thing\n\nfunc Contains(p int) bool { return p > 0 }\n",
			new:  "package thing\n\nfunc Contains(p int, extra int) bool { return p > 0 }\n",
			want: "changed from",
		},
		{
			name: "a removed struct field",
			old:  "package thing\n\ntype Point struct {\n\tX, Y float64\n}\n",
			new:  "package thing\n\ntype Point struct {\n\tX float64\n}\n",
			want: "removed",
		},
		{
			name: "an added struct field",
			old:  "package thing\n\ntype Point struct {\n\tX float64\n}\n",
			new:  "package thing\n\ntype Point struct {\n\tX, Y float64\n}\n",
			want: "added",
		},
		{
			name: "a changed constant value",
			old:  "package thing\n\nconst Inset = 2\n",
			new:  "package thing\n\nconst Inset = 7\n",
			want: "value changed",
		},
		{
			name: "a changed method signature",
			old:  "package thing\n\ntype Point struct{ X float64 }\n\nfunc (p Point) String() string { return \"\" }\n",
			new:  "package thing\n\ntype Point struct{ X float64 }\n\nfunc (p Point) String(prefix string) string { return \"\" }\n",
			want: "changed from",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			oldDir := module(t, testCase.old)
			newDir := module(t, testCase.new)

			report := changes(t, oldDir, newDir)
			if len(report.Changes) == 0 {
				t.Fatal("the change was not reported")
			}

			found := false
			for _, change := range report.Changes {
				if strings.Contains(change.Message, testCase.want) {
					found = true
				}
			}
			if !found {
				t.Errorf("no change mentions %q: %v", testCase.want, report.Changes)
			}
		})
	}
}

// A change to the body of a function is not a change to the API, and the
// gate must stay quiet about it.
func TestTheGateIgnoresTheBodies(t *testing.T) {
	oldDir := module(t, "package thing\n\nfunc Value() int { return 1 }\n")
	newDir := module(t, "package thing\n\nfunc Value() int { return 2 }\n")

	report := changes(t, oldDir, newDir)
	if len(report.Changes) != 0 {
		t.Errorf("the gate reported %v", report.Changes)
	}
}

// A new exported identifier is a compatible change: it is reported, but it
// is not a break.
func TestTheGateClassifiesAnAddition(t *testing.T) {
	oldDir := module(t, "package thing\n\nfunc Value() int { return 1 }\n")
	newDir := module(t, "package thing\n\nfunc Value() int { return 1 }\n\nfunc Other() int { return 2 }\n")

	report := changes(t, oldDir, newDir)
	if len(report.Changes) != 1 {
		t.Fatalf("the report is %v, want one change", report.Changes)
	}
	if !report.Changes[0].Compatible {
		t.Errorf("the change is not compatible: %v", report.Changes[0])
	}
}

// The public packages are the ones a host depends on. The command-line
// tools, the examples and the internal packages are not.
func TestThePublicPackagesAreFound(t *testing.T) {
	dir := t.TempDir()

	write(t, filepath.Join(dir, "go.mod"), "module example.com/thing\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "thing", "thing.go"), "package thing\n")
	write(t, filepath.Join(dir, "other", "other.go"), "package other\n")
	write(t, filepath.Join(dir, "internal", "internal.go"), "package internal\n")
	write(t, filepath.Join(dir, "cmd", "main.go"), "package main\n")
	write(t, filepath.Join(dir, "examples", "main.go"), "package main\n")

	names, err := publicPackages(dir)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"other", "thing"}
	if len(names) != len(want) {
		t.Fatalf("the public packages are %v, want %v", names, want)
	}
	for i, name := range want {
		if names[i] != name {
			t.Errorf("the public packages are %v, want %v", names, want)
			break
		}
	}
}
