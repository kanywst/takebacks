package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// watched are the system calls that could touch something: all with a path, all
// about connections and processes, and every kind of writing or changing.
const watched = "trace=%file,%network,%process,write,writev,pwrite64,pwritev,pwritev2,sendfile,splice,tee,vmsplice," +
	"copy_file_range,ftruncate,fallocate,fchmod,fchown,fsetxattr,fremovexattr,ioctl,io_uring_setup,io_uring_enter"

// mayRead are the files and folders that the program and the Go runtime may look
// at. A new line needs a reason in the pull request.
var mayRead = []string{
	"/etc/localtime", "/usr/share/zoneinfo/", "/usr/share/lib/zoneinfo/", "/usr/lib/locale/TZ/", "/etc/zoneinfo/",
	"/sys/kernel/mm/transparent_hugepage/hpage_pmd_size", "/proc/self/", "/sys/fs/cgroup/",
}

var (
	callPattern = regexp.MustCompile(`^(\d+ +)?([a-z0-9_]+)\((.*)$`)
	pathPattern = regexp.MustCompile(`^(?:AT_FDCWD, )?"([^"]*)"`)
	writing     = regexp.MustCompile(`O_(WRONLY|RDWR|CREAT|TRUNC|APPEND|TMPFILE)`)

	// When the program ends, the kernel stops the other threads. If one of them is
	// about to make a call, strace can no longer read which one, and the call is
	// never made.
	stoppedThread = regexp.MustCompile(`^\d+ +\?\?\?\( <unfinished \.\.\.>$`)
)

// touched gives every line of a trace that is not allowed.
func touched(trace string) []string {
	var found []string
	started, ending := false, false
	for line := range strings.Lines(trace) {
		line = strings.TrimSpace(line)
		call := callPattern.FindStringSubmatch(line)
		if call == nil {
			// The end of a call that was judged before, or the end of a thread.
			if strings.Contains(line, " resumed>") || strings.HasSuffix(line, "+++") || strings.HasSuffix(line, "---") {
				continue
			}
			if ending && stoppedThread.MatchString(line) {
				continue
			}
			found = append(found, line)
			continue
		}
		name, rest := call[2], call[3]
		ending = ending || name == "exit_group"
		if name == "execve" && !started {
			started = true
			continue
		}
		if !mayCall(name, rest) {
			found = append(found, line)
		}
	}
	if !started {
		found = append(found, "the start of the program is not in the trace")
	}
	return found
}

func mayCall(name, rest string) bool {
	switch name {
	case "exit", "exit_group", "arch_prctl":
		return true
	case "write", "writev":
		return strings.HasPrefix(rest, "1, ") || strings.HasPrefix(rest, "2, ")
	case "clone", "clone3":
		return strings.Contains(rest, "CLONE_THREAD")
	case "tgkill":
		return strings.Contains(rest, "SIGURG") // the runtime wakes its own threads
	case "fstat":
		return true // it asks about a stream that is open already
	case "open", "openat":
		return !writing.MatchString(rest) && isOnList(rest)
	case "stat", "lstat", "newfstatat", "statx", "access", "faccessat", "faccessat2", "readlink", "readlinkat":
		return isOnList(rest) || strings.Contains(rest, `, "", `) && strings.Contains(rest, "AT_EMPTY_PATH")
	}
	return false
}

func isOnList(rest string) bool {
	path := pathPattern.FindStringSubmatch(rest)
	return path != nil && !strings.Contains(path[1], "/../") && slices.ContainsFunc(mayRead, func(allowed string) bool {
		return path[1] == allowed || strings.HasSuffix(allowed, "/") && strings.HasPrefix(path[1], allowed)
	})
}

// trace runs a program under strace, in a new folder that has to stay empty.
func trace(t *testing.T, input string, call ...string) (text string, left []os.DirEntry) {
	t.Helper()
	folder, output := t.TempDir(), filepath.Join(t.TempDir(), "trace")
	c := exec.Command("strace", append([]string{"-f", "-qq", "-e", watched, "-o", output}, call...)...)
	c.Dir, c.Env = folder, []string{"TZ=Asia/Tokyo", "TERM=xterm"}
	if input != "" {
		c.Stdin = strings.NewReader(input)
	}
	r := run(t, c)
	written, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("there is no trace: %v, %s", err, r.stderr)
	}
	left, err = os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	return string(written), left
}

func TestTouchesNothing(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it needs Linux with strace, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	runs := []struct {
		input     string
		arguments []string
	}{
		{arguments: []string{demo[0].command}}, {arguments: []string{demo[1].command}}, {arguments: []string{demo[2].command}},
		{arguments: []string{demo[3].command}}, {arguments: []string{`rm -rf "$HOME"/*`}},
		{arguments: nil}, {arguments: []string{"--rna"}}, {arguments: []string{"--list"}},
		{input: demo[4].command},
		{arguments: []string{demo[1].command, "--ran", "2026-12-26T03:10"}},
		{arguments: []string{demo[2].command, "--json"}},
		{arguments: []string{"docker volume rm pgdata cache logs"}},
	}
	for _, r := range runs {
		text, left := trace(t, r.input, append([]string{program}, r.arguments...)...)
		if found := touched(text); len(found) > 0 || len(left) > 0 {
			t.Errorf("%q %q: files %v\n%s", r.input, r.arguments, left, strings.Join(found, "\n"))
		}
	}

	// The same look at a program that does three forbidden things finds them all.
	sample := filepath.Join(t.TempDir(), "touches")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", sample, "../../internal/checks/testdata/touches")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	text, left := trace(t, "", sample)
	found := strings.Join(touched(text), "\n")
	for what, pattern := range map[string]string{
		"the file": `open(at)?\(.*"proof".*O_CREAT`, "the program": `execve\("/bin/true"`,
		"the new process": `(clone3?|v?fork)\(`, "the connection": `connect\(.*127\.0\.0\.1`,
	} {
		if !regexp.MustCompile(pattern).MatchString(found) {
			t.Errorf("%s of the sample was not found in\n%s", what, found)
		}
	}
	if len(left) != 1 {
		t.Errorf("the sample left %v", left)
	}
}

func TestWhatATraceMayHave(t *testing.T) {
	const start = `10 execve("/tmp/takebacks", ["takebacks"], 0x7ffd /* 2 vars */) = 0` + "\n"
	for line, want := range map[string]bool{
		`10 openat(AT_FDCWD, "/etc/localtime", O_RDONLY) = 3`:                                  true,
		`10 openat(AT_FDCWD, "/usr/share/zoneinfo/Asia/Tokyo", O_RDONLY|O_CLOEXEC) = 3`:        true,
		`10 clone(child_stack=0xc000, flags=CLONE_VM|CLONE_FS|CLONE_THREAD <unfinished ...>`:   true,
		`10 <... clone resumed>) = 11`:                                                         true,
		`10 write(1, "YES"..., 3) = 3`:                                                         true,
		`11 +++ exited with 0 +++`:                                                             true,
		`10 write(3, "x", 1) = 1`:                                                              false,
		`10 openat(AT_FDCWD, "/etc/passwd", O_RDONLY) = 3`:                                     false,
		`10 openat(AT_FDCWD, "/usr/share/zoneinfo/../../../etc/passwd", O_RDONLY) = 3`:         false,
		`10 openat(AT_FDCWD, "/etc/localtime", O_RDWR) = 3`:                                    false,
		`10 openat(AT_FDCWD, "/home/x/.aws/credentials", O_RDONLY) = -1 ENOENT (No such file)`: false,
		`10 clone(child_stack=NULL, flags=CLONE_VM|CLONE_VFORK|SIGCHLD) = 12`:                  false,
		`12 execve("/bin/true", ["true"], 0x7ffd /* 2 vars */) = 0`:                            false,
		`10 socket(AF_INET, SOCK_STREAM, IPPROTO_IP) = 3`:                                      false,
		`10 unlinkat(AT_FDCWD, "a", 0) = 0`:                                                    false,
		`10 kill(10, SIGTERM) = 0`:                                                             false,
		`something that nobody knows`:                                                          false,
	} {
		if found := touched(start + line + "\n"); (len(found) == 0) != want {
			t.Errorf("%s: found %q", line, found)
		}
	}
	const unreadable, exit = "11 ???( <unfinished ...>\n", "10 exit_group(0 <unfinished ...>\n"
	if found := touched(start + exit + unreadable + "10 <... exit_group resumed>) = ?\n"); len(found) > 0 {
		t.Errorf("a thread that is stopped at the end: found %q", found)
	}
	for _, text := range []string{unreadable + exit, exit + `11 ???("/etc/passwd" <unfinished ...>` + "\n"} {
		if len(touched(start+text)) == 0 {
			t.Errorf("nothing was found in\n%s", text)
		}
	}
	if len(touched("")) == 0 {
		t.Error("an empty trace shows nothing and must not pass")
	}
}
