// Package checks has only tests. They look at the code and at the workflow file,
// and not at what the program answers.
package checks

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	module      = "github.com/kanywst/takebacks/"
	mainPackage = module + "cmd/takebacks"
	samples     = module + "internal/checks/testdata/"
)

var targets = []string{"linux/amd64", "linux/arm64", "darwin/amd64", "darwin/arm64"}

// everything means that a package may be used without a limit.
var everything = []string{"*"}

// allowed is the list of what our own code may use. A new line needs a reason in
// the pull request.
var allowed = map[string][]string{
	"os": {
		"Args", "Stdin", "Stdout", "Stderr", "Getenv", "Exit", "ModeCharDevice",
		"File", "File.Read", "File.Write", "File.Stat",
	},
	"io/fs":         {"FileInfo", "FileInfo.Mode", "FileMode", "ModeCharDevice"},
	"os/signal":     {"Ignore"},
	"syscall":       {"SIGPIPE"},
	"runtime":       {"Callers", "CallersFrames", "Frame", "Frames", "Frames.Next"},
	"runtime/debug": {"ReadBuildInfo", "BuildInfo", "Module"},

	"bytes": everything, "cmp": everything, "errors": everything, "fmt": everything, "io": everything,
	"maps": everything, "slices": everything, "strconv": everything, "strings": everything, "time": everything,
	"unicode": everything, "unicode/utf8": everything,
}

// allowedOnlyIn is what one package may use besides that.
var allowedOnlyIn = map[string]map[string][]string{
	// The only part of the program that writes JSON.
	"internal/present": {
		"encoding/json": {"NewEncoder", "Encoder.Encode", "Encoder.SetEscapeHTML", "Encoder.SetIndent"},
	},
	// Only tests use it, so it may read the schema file.
	"internal/present/presenttest": {
		"encoding/json": {"NewDecoder", "Decoder.Decode", "Decoder.DisallowUnknownFields", "Decoder.Token", "Decoder.UseNumber", "Number", "Number.Float64", "Number.String"},
		"os":            {"Getenv", "Getwd", "MkdirAll", "ReadFile", "Stat", "WriteFile"},
		"crypto/sha256": {"Sum256"},
		"path/filepath": everything, "reflect": {"DeepEqual"}, "regexp": everything, "testing": everything,
	},
}

// onlyForTests are the starts from which the packages for tests are looked at. No
// program pulls them in.
var onlyForTests = []string{"internal/demo", "internal/present/presenttest"}

// clock is what gives another result each time or on each computer.
var clock = []string{
	"Now", "Since", "Until", "Local", "Time.Local", "LoadLocation", "Sleep", "After", "AfterFunc", "Tick", "NewTimer", "NewTicker",
}

// arrows says which of our packages each one may use.
var arrows = map[string][]string{
	"cmd/takebacks":    {"internal/cli"},
	"internal/cli":     {"internal/engine", "internal/present", "internal/rules", "internal/safe"},
	"internal/engine":  {"internal/plain", "internal/rules", "internal/shell"},
	"internal/present": {"internal/engine", "internal/rules", "internal/safe"},
	"internal/plain":   nil,
	"internal/rules":   nil,
	"internal/safe":    nil,
	"internal/shell":   nil,

	"internal/demo":                {"internal/rules"},
	"internal/present/presenttest": {"internal/safe"},
}

// listed is what the go command says about a package.
type listed struct {
	ImportPath, Dir, Export string
	GoFiles, Imports        []string

	CgoFiles, CFiles, CXXFiles, MFiles, HFiles, FFiles, SFiles, SwigFiles, SwigCXXFiles, SysoFiles []string
}

func (l listed) notGo() []string {
	return slices.Concat(l.CgoFiles, l.CFiles, l.CXXFiles, l.MFiles, l.HFiles, l.FFiles, l.SFiles, l.SwigFiles, l.SwigCXXFiles, l.SysoFiles)
}

// list gives a program with every package in it, as it is built for a target.
func list(t *testing.T, target, path string) map[string]listed {
	t.Helper()
	system, processor, _ := strings.Cut(target, "/")
	command := exec.Command("go", "list", "-deps", "-export", "-json", path)
	command.Env = append(os.Environ(), "GOOS="+system, "GOARCH="+processor, "CGO_ENABLED=0")
	command.Stderr = os.Stderr
	output, err := command.Output()
	if err != nil {
		t.Fatalf("%s for %s cannot be listed: %v", path, target, err)
	}
	packages := map[string]listed{}
	for decoder := json.NewDecoder(strings.NewReader(string(output))); ; {
		var p listed
		if err := decoder.Decode(&p); errors.Is(err, io.EOF) {
			return packages
		} else if err != nil {
			t.Fatal(err)
		}
		packages[p.ImportPath] = p
	}
}

// use is one place in our code that uses something of another package.
type use struct {
	where, pkg, name string
	isCode           bool // a function or a variable, and not a type, a constant or a method
}

// uses asks the type checker, so another name for a package hides nothing. The
// second list has what is not allowed whatever its name is.
func uses(t *testing.T, target string, packages map[string]listed, p listed) (all []use, refused []string) {
	t.Helper()
	files := token.NewFileSet()
	var parsed []*ast.File
	for _, name := range p.GoFiles {
		file, err := parser.ParseFile(files, filepath.Join(p.Dir, name), nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, file)
		ast.Inspect(file, func(node ast.Node) bool {
			// This is a field, and fields are not looked at below.
			if identifier, ok := node.(*ast.Ident); ok && identifier.Name == "InsecureSkipVerify" {
				refused = append(refused, "the name InsecureSkipVerify in "+name)
			}
			return true
		})
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if strings.HasPrefix(comment.Text, "//go:linkname") || strings.HasPrefix(comment.Text, "//go:cgo_") {
					refused = append(refused, "a link to a hidden function in "+name)
				}
			}
		}
	}
	for _, name := range p.notGo() {
		refused = append(refused, "a file that is not Go: "+name)
	}
	info := types.Info{Uses: map[*ast.Ident]types.Object{}}
	_, processor, _ := strings.Cut(target, "/")
	config := types.Config{
		Importer: importer.ForCompiler(files, "gc", func(path string) (io.ReadCloser, error) {
			if packages[path].Export == "" {
				return nil, fmt.Errorf("nothing is known about %s", path)
			}
			return os.Open(packages[path].Export)
		}),
		Sizes: types.SizesFor("gc", processor),
	}
	if _, err := config.Check(p.ImportPath, files, parsed, &info); err != nil {
		t.Fatal(err)
	}
	for _, path := range p.Imports {
		all = append(all, use{where: "import", pkg: path})
	}
	for identifier, object := range info.Uses {
		if object.Pkg() == nil || object.Pkg().Path() == p.ImportPath {
			continue
		}
		name, isCode, counts := nameOf(object)
		if counts {
			position := files.Position(identifier.Pos())
			where := fmt.Sprintf("%s:%d", filepath.Base(position.Filename), position.Line)
			all = append(all, use{where: where, pkg: object.Pkg().Path(), name: name, isCode: isCode})
		}
	}
	return all, refused
}

// nameOf gives File.Read for a method. A field of a struct does nothing by
// itself, and a local variable cannot be used from outside.
func nameOf(object types.Object) (name string, isCode, counts bool) {
	switch object := object.(type) {
	case *types.PkgName:
		return "", false, false
	case *types.Var:
		return object.Name(), true, !object.IsField()
	case *types.Func:
		receiver := object.Signature().Recv()
		if receiver == nil {
			return object.Name(), true, true
		}
		of := receiver.Type()
		if pointer, ok := of.(*types.Pointer); ok {
			of = pointer.Elem()
		}
		if named, ok := of.(*types.Named); ok {
			return named.Obj().Name() + "." + object.Name(), false, true
		}
	}
	return object.Name(), false, true
}

// takebacksLimits gives the list for one package of takebacks.
func takebacksLimits(ours string) map[string][]string {
	limits := maps.Clone(allowed)
	maps.Copy(limits, allowedOnlyIn[ours])
	return limits
}

// forbiddenUses names everything in our packages that is not on the list of the
// package.
func forbiddenUses(t *testing.T, target, path string, limits func(ours string) map[string][]string) []string {
	t.Helper()
	packages := list(t, target, path)
	found := map[string]bool{}
	for path, p := range packages {
		ours, isOurs := strings.CutPrefix(path, module)
		if !isOurs {
			continue
		}
		allowed := limits(ours)
		all, refused := uses(t, target, packages, p)
		for _, what := range refused {
			found[what] = true
		}
		for _, u := range all {
			if names, ok := allowed[u.pkg]; strings.HasPrefix(u.pkg, module) || ok && (u.name == "" || slices.Contains(names, "*") || slices.Contains(names, u.name)) {
				continue
			}
			found[strings.TrimSuffix(u.pkg+"."+u.name, ".")] = true
		}
	}
	return slices.Sorted(maps.Keys(found))
}

func forbiddenPackages(all []string) []string {
	var found []string
	for _, path := range all {
		switch path {
		case "net", "os/exec", "os/user", "plugin", "log", "log/syslog", "runtime/cgo":
			found = append(found, path)
		default:
			if strings.HasPrefix(path, "net/") {
				found = append(found, path)
			}
		}
	}
	slices.Sort(found)
	return found
}

func TestOurCodeUsesOnlyWhatIsAllowed(t *testing.T) {
	for _, target := range targets {
		if found := forbiddenUses(t, target, mainPackage, takebacksLimits); len(found) > 0 {
			t.Errorf("%s: %q", target, found)
		}
		if found := forbiddenPackages(slices.Collect(maps.Keys(list(t, target, mainPackage)))); len(found) > 0 {
			t.Errorf("%s: the program has the packages %q", target, found)
		}
	}
}

func TestThePackagesForTestsUseOnlyWhatIsAllowed(t *testing.T) {
	for _, start := range onlyForTests {
		if found := forbiddenUses(t, "linux/amd64", module+start, takebacksLimits); len(found) > 0 {
			t.Errorf("%s: %q", start, found)
		}
		if found := brokenArrows(t, module+start, arrows, onlyTheStartHasAClock); len(found) > 0 {
			t.Errorf("%s: %q", start, found)
		}
	}
}

// inTheProgram names the packages for tests that are a part of a program.
func inTheProgram(t *testing.T, target, path string) []string {
	t.Helper()
	packages := list(t, target, path)
	return slices.DeleteFunc(slices.Clone(onlyForTests), func(ours string) bool {
		_, found := packages[module+ours]
		return !found
	})
}

func TestNoProgramHasThePackagesForTests(t *testing.T) {
	for _, path := range []string{mainPackage, quotePackage} {
		for _, target := range targets {
			if found := inTheProgram(t, target, path); len(found) > 0 {
				t.Errorf("%s: %s has %q", target, path, found)
			}
		}
	}
	const sample = "internal/checks/testdata/onlyfortests"
	if got := inTheProgram(t, "linux/amd64", module+sample); !slices.Equal(got, onlyForTests) {
		t.Errorf("in the sample, got %q", got)
	}
	want := []string{"encoding/json", "encoding/json.Encoder.Encode", "encoding/json.NewEncoder"}
	if got := forbiddenUses(t, "linux/amd64", module+sample, takebacksLimits); !slices.Equal(got, want) {
		t.Errorf("in the sample, got %q, want %q", got, want)
	}
	withSample := maps.Clone(arrows)
	withSample[sample] = arrows["cmd/takebacks"]
	want = []string{sample + " uses internal/demo", sample + " uses internal/present/presenttest"}
	if got := brokenArrows(t, module+sample, withSample, onlyTheStartHasAClock); !slices.Equal(got, want) {
		t.Errorf("in the sample, got %q, want %q", got, want)
	}
}

func TestSamplesOfForbiddenCodeAreFound(t *testing.T) {
	got := forbiddenUses(t, "linux/amd64", samples+"forbidden", takebacksLimits)
	want := []string{
		"a file that is not Go: jump_amd64.s", "a link to a hidden function in main.go", "context", "context.Background",
		"io/ioutil", "io/ioutil.ReadFile", "net", "net.Dial",
		"os.Chmod", "os.DirFS", "os.File.Chmod", "os.Mkdir", "os.Open", "os.OpenFile", "os.OpenRoot", "os.ReadDir", "os.ReadFile",
		"os.Remove", "os.Rename", "os.StartProcess", "os.WriteFile", "os.Root.Create",
		"os.ProcAttr",
		"os/exec", "os/exec.Command", "os/exec.Cmd.Run",
		"syscall.Kill", "syscall.SIGTERM", "unsafe", "unsafe.Pointer",
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
	// This file is built only for one of the targets.
	for target, want := range map[string][]string{"linux/arm64": {"os.Remove"}, "linux/amd64": nil, "darwin/arm64": nil} {
		if got := forbiddenUses(t, target, samples+"onetarget", takebacksLimits); !slices.Equal(got, want) {
			t.Errorf("%s: got %q", target, got)
		}
	}
	packages := slices.Collect(maps.Keys(list(t, "linux/amd64", samples+"packages")))
	found := forbiddenPackages(append(packages, "runtime/cgo"))
	for _, want := range []string{"log", "log/syslog", "net", "net/http", "net/netip", "os/exec", "os/user", "plugin", "runtime/cgo"} {
		if !slices.Contains(found, want) {
			t.Errorf("%s was not found", want)
		}
	}
}

// These say whether only the start of a program may ask for the time.
const (
	onlyTheStartHasAClock = false
	mayUseTheClock        = true
)

// brokenArrows names every package that uses another one that it may not know.
func brokenArrows(t *testing.T, path string, arrows map[string][]string, clockIsFree bool) []string {
	t.Helper()
	packages := list(t, "linux/amd64", path)
	found := map[string]bool{}
	for path, p := range packages {
		from, ours := strings.CutPrefix(path, module)
		if !ours {
			continue
		}
		may, known := arrows[from]
		if !known {
			found[from+" is not on the list"] = true
		}
		all, _ := uses(t, "linux/amd64", packages, p)
		for _, u := range all {
			if to, ours := strings.CutPrefix(u.pkg, module); ours {
				if !slices.Contains(may, to) {
					found[from+" uses "+to] = true
				}
				// The output knows only the types of the engine and the rules.
				if strings.HasSuffix(from, "present") && !strings.HasSuffix(to, "safe") && u.isCode {
					found[from+" uses the code "+u.name] = true
				}
			}
			if !clockIsFree && u.pkg == "time" && slices.Contains(clock, u.name) && !strings.HasPrefix(from, "cmd/") {
				found[from+" asks for the time with "+u.name] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(found))
}

func TestEachPartUsesOnlyTheOnesItMayKnow(t *testing.T) {
	if found := brokenArrows(t, mainPackage, arrows, onlyTheStartHasAClock); len(found) > 0 {
		t.Errorf("%q", found)
	}
	const folder = "internal/checks/testdata/arrows"
	got := brokenArrows(t, module+folder, map[string][]string{
		folder: {folder + "/present"}, folder + "/present": {"internal/engine"},
		"internal/engine": arrows["internal/engine"], "internal/plain": nil, "internal/rules": nil, "internal/shell": nil,
	}, onlyTheStartHasAClock)
	want := []string{
		folder + " asks for the time with Now",
		folder + " uses internal/plain",
		folder + "/present uses internal/rules",
		folder + "/present uses the code Ask",
		folder + "/present uses the code Shipped",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}
