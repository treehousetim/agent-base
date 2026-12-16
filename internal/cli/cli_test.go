package cli

// Ways this can fail, each covered by a test below:
//
//  - init: no AGENTS.md yet; an AGENTS.md with the person's own text;
//    a CLAUDE.md that doesn't import AGENTS.md.
//  - add: unknown module; module already installed; modules added out of
//    order; nothing but the new block may change.
//  - remove: module not installed; module edited by the person; text
//    outside the markers must survive byte for byte.
//  - upgrade: module unchanged; module changed in base; module edited by
//    the person; module installed by a newer base; nothing to do.
//  - status: every state a module can be in.
//  - markers: unclosed, stray close, nested, duplicate, malformed. No
//    command may write to a file whose markers it can't trust.
//  - modules: the same name in two folders; the real files must load.
//  - line endings: an AGENTS.md with Windows line endings must keep
//    them, and its modules must not look edited.
//  - options: every usual spelling of help and version must work, in any
//    position, and change nothing; an unknown option must not be taken
//    for a module name.
//  - self-update: a bad or missing checksum, an archive without the
//    binary, no release found, a folder it can't write to, and a build
//    that isn't a release must all leave the installed file as it was;
//    the latest release must not be downloaded again; no leftover files.
//  - network: no command but self-update may use it.
//  - list: every spelling of the installed filter must show only what is
//    installed; an installed module must carry a check mark, and bold
//    only when the output is a terminal; any other word after list, and
//    -i on another command, is an error.
//  - stacks: a stack must bring its parts; a part already installed is
//    left alone; the parts line must not be installed; a stack that names
//    a missing part or another stack is an error.

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	agentbase "github.com/treehousetim/agent-base"
)

var fsV1 = fstest.MapFS{
	"base.md":    {Data: []byte("# Base\n\n- Be careful.\n")},
	"start.md":   {Data: []byte("# Start\n\nBegin here.\n")},
	"lang/go.md": {Data: []byte("# Go\n\n- Use gofmt.\n")},
	"area/ui.md": {Data: []byte("# UI\n\n- No emoji.\n")},
}

var fsV2 = fstest.MapFS{
	"base.md":     {Data: []byte("# Base\n\n- Be careful.\n")},
	"start.md":    {Data: []byte("# Start\n\nBegin here.\n")},
	"lang/go.md":  {Data: []byte("# Go\n\n- Use gofmt.\n- Run go vet.\n")},
	"lang/php.md": {Data: []byte("# PHP\n\n- Strict types.\n")},
	"area/ui.md":  {Data: []byte("# UI\n\n- No emoji.\n")},
}

type project struct {
	t   *testing.T
	dir string
}

func newProject(t *testing.T) *project {
	t.Helper()
	return &project{t: t, dir: t.TempDir()}
}

// run executes one command and returns its exit code and combined output.
func (p *project) run(modules fstest.MapFS, version string, args ...string) (int, string) {
	p.t.Helper()
	var out bytes.Buffer
	app := &App{Modules: modules, Version: version, Dir: p.dir, Out: &out, Err: &out}
	return app.Run(args), out.String()
}

func (p *project) mustRun(modules fstest.MapFS, version string, args ...string) string {
	p.t.Helper()
	code, out := p.run(modules, version, args...)
	if code != 0 {
		p.t.Fatalf("base %s: exit %d\n%s", strings.Join(args, " "), code, out)
	}
	return out
}

func (p *project) write(name, content string) {
	p.t.Helper()
	if err := os.WriteFile(filepath.Join(p.dir, name), []byte(content), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

func (p *project) exists(name string) bool {
	_, err := os.Stat(filepath.Join(p.dir, name))
	return err == nil
}

func (p *project) read(name string) string {
	p.t.Helper()
	b, err := os.ReadFile(filepath.Join(p.dir, name))
	if err != nil {
		p.t.Fatal(err)
	}
	return string(b)
}

// headings returns the module names in the order their blocks appear.
func headings(agents string) []string {
	var names []string
	for _, m := range regexp.MustCompile(`(?m)^<!-- base:(\S+) `).FindAllStringSubmatch(agents, -1) {
		names = append(names, m[1])
	}
	return names
}

func TestInitCreatesAgentsAndClaudeFiles(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV1, "v0.0.1", "init")

	agents := p.read("AGENTS.md")
	want := "<!-- base:base v0.0.1 " + hashOf("# Base\n\n- Be careful.") + " -->\n# Base\n\n- Be careful.\n<!-- /base:base -->\n"
	if agents != want {
		t.Errorf("AGENTS.md =\n%s\nwant\n%s", agents, want)
	}
	if got := p.read("CLAUDE.md"); got != "@AGENTS.md\n" {
		t.Errorf("CLAUDE.md = %q", got)
	}
}

func TestInitPutsBlocksAboveExistingText(t *testing.T) {
	p := newProject(t)
	p.write("AGENTS.md", "# Mine\n\nMy notes.\n")
	p.mustRun(fsV1, "v0.0.1", "init", "go")

	agents := p.read("AGENTS.md")
	if !strings.HasSuffix(agents, "<!-- /base:go -->\n\n# Mine\n\nMy notes.\n") {
		t.Errorf("own text not kept below the blocks:\n%s", agents)
	}
	if got := headings(agents); strings.Join(got, ",") != "base,go" {
		t.Errorf("blocks = %v", got)
	}
}

func TestInitLeavesAnExistingClaudeFileAlone(t *testing.T) {
	p := newProject(t)
	p.write("CLAUDE.md", "# Claude notes\n")
	out := p.mustRun(fsV1, "v0.0.1", "init")

	if got := p.read("CLAUDE.md"); got != "# Claude notes\n" {
		t.Errorf("CLAUDE.md was changed: %q", got)
	}
	if !strings.Contains(out, "@AGENTS.md") {
		t.Errorf("no note about the missing import:\n%s", out)
	}
}

func TestInitTwiceChangesNothing(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV1, "v0.0.1", "init", "go")
	before := p.read("AGENTS.md")
	p.mustRun(fsV1, "v0.0.1", "init", "go")
	if p.read("AGENTS.md") != before {
		t.Error("second init changed AGENTS.md")
	}
}

func TestAddKeepsBlocksInOrder(t *testing.T) {
	p := newProject(t)
	p.write("AGENTS.md", "# Mine\n")
	p.mustRun(fsV1, "v0.0.1", "add", "ui")
	p.mustRun(fsV1, "v0.0.1", "add", "go")
	p.mustRun(fsV1, "v0.0.1", "add", "base")

	agents := p.read("AGENTS.md")
	if got := headings(agents); strings.Join(got, ",") != "base,go,ui" {
		t.Errorf("blocks = %v, want base, go, ui", got)
	}
	if !strings.HasSuffix(agents, "<!-- /base:ui -->\n\n# Mine\n") {
		t.Errorf("own text moved:\n%s", agents)
	}
}

func TestAddUnknownModuleChangesNothing(t *testing.T) {
	p := newProject(t)
	p.write("AGENTS.md", "# Mine\n")
	code, out := p.run(fsV1, "v0.0.1", "add", "go", "cobol")
	if code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
	if !strings.Contains(out, "cobol") {
		t.Errorf("error doesn't name the module:\n%s", out)
	}
	if p.read("AGENTS.md") != "# Mine\n" {
		t.Error("AGENTS.md was changed")
	}
}

func TestAddAlreadyInstalledChangesNothing(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV1, "v0.0.1", "init", "go")
	before := p.read("AGENTS.md")
	out := p.mustRun(fsV2, "v0.0.2", "add", "go")
	if p.read("AGENTS.md") != before {
		t.Error("add replaced an installed module")
	}
	if !strings.Contains(out, "already installed") {
		t.Errorf("output: %s", out)
	}
}

func TestAddThenRemoveRestoresTheFile(t *testing.T) {
	for _, original := range []string{"# Mine\n\nMy notes.\n", "# Mine\n\n\nTwo blank lines above.\n\n", "no heading"} {
		p := newProject(t)
		p.write("AGENTS.md", original)
		p.mustRun(fsV1, "v0.0.1", "add", "base", "go", "ui")
		p.mustRun(fsV1, "v0.0.1", "remove", "go")
		p.mustRun(fsV1, "v0.0.1", "remove", "ui", "base")
		want := original
		if !strings.HasSuffix(want, "\n") {
			want += "\n"
		}
		if got := p.read("AGENTS.md"); got != want {
			t.Errorf("after add and remove:\n%q\nwant\n%q", got, want)
		}
	}
}

func TestRemoveNotInstalled(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV1, "v0.0.1", "init")
	before := p.read("AGENTS.md")
	code, _ := p.run(fsV1, "v0.0.1", "remove", "base", "go")
	if code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	if p.read("AGENTS.md") != before {
		t.Error("AGENTS.md was changed")
	}
}

func TestRemoveRefusesAnEditedModule(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV1, "v0.0.1", "init", "go")
	p.write("AGENTS.md", strings.Replace(p.read("AGENTS.md"), "- Use gofmt.", "- Use gofmt.\n- My own rule.", 1))
	before := p.read("AGENTS.md")

	code, out := p.run(fsV1, "v0.0.1", "remove", "go")
	if code != 1 || p.read("AGENTS.md") != before {
		t.Errorf("edited module removed without --force (exit %d)\n%s", code, out)
	}
	p.mustRun(fsV1, "v0.0.1", "remove", "--force", "go")
	if strings.Contains(p.read("AGENTS.md"), "base:go") {
		t.Error("--force didn't remove the module")
	}
}

func TestUpgrade(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV1, "v0.0.1", "init", "go", "ui")
	p.write("AGENTS.md", strings.Replace(p.read("AGENTS.md"), "- No emoji.", "- No emoji.\n- My own rule.", 1)+"\n# Mine\n")

	out := p.mustRun(fsV2, "v0.0.2", "upgrade")
	agents := p.read("AGENTS.md")

	if !strings.Contains(agents, "<!-- base:go v0.0.2 "+hashOf("# Go\n\n- Use gofmt.\n- Run go vet.")+" -->\n# Go\n\n- Use gofmt.\n- Run go vet.\n<!-- /base:go -->") {
		t.Errorf("go was not upgraded:\n%s", agents)
	}
	if !strings.Contains(agents, "<!-- base:base v0.0.1 ") {
		t.Errorf("unchanged module was relabelled:\n%s", agents)
	}
	if !strings.Contains(agents, "- My own rule.\n<!-- /base:ui -->") || !strings.Contains(agents, "<!-- base:ui v0.0.1 ") {
		t.Errorf("edited module was not kept:\n%s", agents)
	}
	if !strings.HasSuffix(agents, "\n# Mine\n") {
		t.Errorf("own text changed:\n%s", agents)
	}
	if !strings.Contains(out, "v0.0.1 -> v0.0.2") || !strings.Contains(out, "edited") {
		t.Errorf("output: %s", out)
	}

	p.mustRun(fsV2, "v0.0.2", "upgrade", "--force", "ui")
	if strings.Contains(p.read("AGENTS.md"), "My own rule") {
		t.Error("--force didn't replace the edited module")
	}
}

func TestUpgradeWithNothingToDo(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV1, "v0.0.1", "init", "go")
	before := p.read("AGENTS.md")
	out := p.mustRun(fsV1, "v0.0.3", "upgrade")
	if p.read("AGENTS.md") != before {
		t.Error("upgrade changed a file that was up to date")
	}
	if !strings.Contains(out, "up to date") {
		t.Errorf("output: %s", out)
	}
}

func TestUpgradeSkipsAModuleFromANewerBase(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV2, "v0.0.2", "init", "go")
	before := p.read("AGENTS.md")
	out := p.mustRun(fsV1, "v0.0.1", "upgrade")
	if p.read("AGENTS.md") != before {
		t.Error("an older base downgraded a module")
	}
	if !strings.Contains(out, "newer") {
		t.Errorf("output: %s", out)
	}
}

func TestStatusStates(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV2, "v0.0.1", "init", "go", "ui", "php")
	agents := strings.Replace(p.read("AGENTS.md"), "- No emoji.", "- No emoji.\n- My own rule.", 1)
	p.write("AGENTS.md", agents)

	// Seen from v0.0.2 with the older module set: go differs, php is gone.
	out := p.mustRun(fsV1, "v0.0.2", "status")
	for module, state := range map[string]string{
		"base": "current",
		"go":   "update available",
		"ui":   "edited",
		"php":  "not in this version of base",
	} {
		line := regexp.MustCompile(`(?m)^\s*` + module + `\s.*$`).FindString(out)
		if !strings.Contains(line, state) {
			t.Errorf("%s: want %q in %q\nfull output:\n%s", module, state, line, out)
		}
	}

	// Seen from an older base: everything was installed by a newer one.
	out = p.mustRun(fsV1, "v0.0.0", "status")
	if !strings.Contains(out, "newer") {
		t.Errorf("no warning that the modules are newer than this base:\n%s", out)
	}
}

func TestStatusWithNothingInstalled(t *testing.T) {
	p := newProject(t)
	out := p.mustRun(fsV1, "v0.0.1", "status")
	if !strings.Contains(out, "base init") {
		t.Errorf("output: %s", out)
	}
}

func TestBrokenMarkersBlockEveryChange(t *testing.T) {
	good := "<!-- base:go v0.0.1 " + hashOf("# Go") + " -->\n# Go\n<!-- /base:go -->\n"
	cases := map[string]string{
		"never closed": "<!-- base:go v0.0.1 " + hashOf("# Go") + " -->\n# Go\n",
		"stray close":  "# Mine\n<!-- /base:go -->\n",
		"nested":       "<!-- base:go v0.0.1 " + hashOf("# Go") + " -->\n<!-- base:ui v0.0.1 " + hashOf("x") + " -->\nx\n<!-- /base:ui -->\n<!-- /base:go -->\n",
		"duplicate":    good + "\n" + good,
		"malformed":    "<!-- base:go -->\n# Go\n<!-- /base:go -->\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			for _, args := range [][]string{{"init"}, {"add", "ui"}, {"remove", "--force", "go"}, {"upgrade", "--force"}} {
				p := newProject(t)
				p.write("AGENTS.md", content)
				code, out := p.run(fsV2, "v0.0.2", args...)
				if code != 1 {
					t.Errorf("base %v: exit %d, want 1\n%s", args, code, out)
				}
				if !strings.Contains(out, "line ") {
					t.Errorf("base %v: error gives no line number:\n%s", args, out)
				}
				if p.read("AGENTS.md") != content {
					t.Errorf("base %v changed a file with broken markers", args)
				}
			}
			p := newProject(t)
			p.write("AGENTS.md", content)
			if code, out := p.run(fsV2, "v0.0.2", "status"); code != 1 || !strings.Contains(out, "line ") {
				t.Errorf("status: exit %d\n%s", code, out)
			}
		})
	}
}

func TestMarkersSitOnTheirOwnLines(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV1, "v0.0.1", "init", "go", "ui")
	for _, line := range strings.Split(p.read("AGENTS.md"), "\n") {
		if strings.Contains(line, "<!--") && !openRe.MatchString(line) && !closeRe.MatchString(line) {
			t.Errorf("marker shares a line with other text: %q", line)
		}
	}
}

func TestDiff(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV1, "v0.0.1", "init", "go")
	out := p.mustRun(fsV2, "v0.0.2", "diff")
	if !strings.Contains(out, "+ - Run go vet.") || !strings.Contains(out, "  - Use gofmt.") {
		t.Errorf("output: %s", out)
	}
	out = p.mustRun(fsV1, "v0.0.1", "diff")
	if !strings.Contains(out, "No differences") {
		t.Errorf("output: %s", out)
	}
}

func TestListStartVersionAndUsage(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV1, "v0.0.1", "init")

	out := p.mustRun(fsV1, "v0.0.1", "list")
	for _, want := range []string{"base", "go", "ui", "installed"} {
		if !strings.Contains(out, want) {
			t.Errorf("list lacks %q:\n%s", want, out)
		}
	}
	if out := p.mustRun(fsV1, "v0.0.1", "start"); out != "# Start\n\nBegin here.\n" {
		t.Errorf("start = %q", out)
	}
	if out := p.mustRun(fsV1, "v0.0.1", "version"); out != "base v0.0.1\n" {
		t.Errorf("version = %q", out)
	}
	if code, _ := p.run(fsV1, "v0.0.1", "frobnicate"); code != 2 {
		t.Errorf("unknown command: exit %d, want 2", code)
	}
	if code, _ := p.run(fsV1, "v0.0.1"); code != 2 {
		t.Errorf("no command: exit %d, want 2", code)
	}
}

func TestSameModuleNameInTwoFolders(t *testing.T) {
	p := newProject(t)
	clash := fstest.MapFS{
		"base.md":    {Data: []byte("# Base\n")},
		"lang/go.md": {Data: []byte("# Go\n")},
		"area/go.md": {Data: []byte("# Go again\n")},
	}
	if code, out := p.run(clash, "v0.0.1", "list"); code != 1 || !strings.Contains(out, "go") {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestRealModulesLoad(t *testing.T) {
	p := newProject(t)
	var out bytes.Buffer
	app := &App{Modules: agentbase.Files, Version: "v0.0.1", Dir: p.dir, Out: &out, Err: &out}
	if code := app.Run([]string{"init", "ui", "spa-php", "spa-go", "typescript", "security"}); code != 0 {
		t.Fatalf("exit %d\n%s", code, out.String())
	}
	if got := headings(p.read("AGENTS.md")); strings.Join(got, ",") != "base,go,javascript-vue,php-slim,typescript,spa-go,spa-php,postgres,security,ui" {
		t.Errorf("blocks = %v", got)
	}
}

func TestWindowsLineEndingsAreKept(t *testing.T) {
	original := "# Mine\r\n\r\nMy notes.\r\n"
	p := newProject(t)
	p.write("AGENTS.md", original)
	p.mustRun(fsV1, "v0.0.1", "init", "go")

	agents := p.read("AGENTS.md")
	if strings.Contains(strings.ReplaceAll(agents, "\r\n", ""), "\n") {
		t.Errorf("a line was written without the file's line ending:\n%q", agents)
	}
	if !strings.HasSuffix(agents, "<!-- /base:go -->\r\n\r\n"+original) {
		t.Errorf("own text changed:\n%q", agents)
	}

	out := p.mustRun(fsV1, "v0.0.1", "status")
	if strings.Contains(out, "edited") {
		t.Errorf("modules look edited:\n%s", out)
	}
	before := p.read("AGENTS.md")
	p.mustRun(fsV1, "v0.0.2", "upgrade")
	if p.read("AGENTS.md") != before {
		t.Error("an upgrade with nothing to do rewrote the file")
	}
	p.mustRun(fsV2, "v0.0.2", "upgrade")
	if !strings.Contains(p.read("AGENTS.md"), "- Run go vet.\r\n<!-- /base:go -->\r\n") {
		t.Errorf("upgrade didn't keep the line endings:\n%q", p.read("AGENTS.md"))
	}
	p.mustRun(fsV2, "v0.0.2", "remove", "go", "base")
	if got := p.read("AGENTS.md"); got != original {
		t.Errorf("after remove: %q, want %q", got, original)
	}
}

var fsStack = fstest.MapFS{
	"base.md":      {Data: []byte("# Base\n\n- Be careful.\n")},
	"lang/go.md":   {Data: []byte("# Go\n\n- Use gofmt.\n")},
	"area/ui.md":   {Data: []byte("# UI\n\n- No emoji.\n")},
	"stack/spa.md": {Data: []byte("<!-- parts: go ui -->\n# SPA\n\n- The two halves agree on errors.\n")},
}

func TestStackInstallsItsParts(t *testing.T) {
	p := newProject(t)
	out := p.mustRun(fsStack, "v0.0.1", "init", "spa")

	agents := p.read("AGENTS.md")
	if got := headings(agents); strings.Join(got, ",") != "base,go,spa,ui" {
		t.Errorf("blocks = %v, want base, go, spa, ui", got)
	}
	if strings.Contains(agents, "parts:") {
		t.Errorf("the parts line was installed:\n%s", agents)
	}
	if !strings.Contains(agents, "<!-- base:spa v0.0.1 "+hashOf("# SPA\n\n- The two halves agree on errors.")+" -->\n# SPA\n") {
		t.Errorf("the stack's own text is wrong:\n%s", agents)
	}
	for _, name := range []string{"go: added", "ui: added", "spa: added"} {
		if !strings.Contains(out, name) {
			t.Errorf("output lacks %q:\n%s", name, out)
		}
	}
	if out := p.mustRun(fsStack, "v0.0.1", "status"); strings.Contains(out, "edited") {
		t.Errorf("a module looks edited:\n%s", out)
	}
	if out := p.mustRun(fsStack, "v0.0.1", "list"); !strings.Contains(out, "go, ui") {
		t.Errorf("list doesn't show the stack's parts:\n%s", out)
	}
}

func TestStackLeavesAnInstalledPartAlone(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsStack, "v0.0.1", "init", "go")
	p.write("AGENTS.md", strings.Replace(p.read("AGENTS.md"), "- Use gofmt.", "- Use gofmt.\n- My own rule.", 1))
	p.mustRun(fsStack, "v0.0.2", "add", "spa")
	agents := p.read("AGENTS.md")
	if !strings.Contains(agents, "- My own rule.\n<!-- /base:go -->") || !strings.Contains(agents, "<!-- base:go v0.0.1 ") {
		t.Errorf("the installed part was replaced:\n%s", agents)
	}
	if got := headings(agents); strings.Join(got, ",") != "base,go,spa,ui" {
		t.Errorf("blocks = %v", got)
	}
}

func TestStackWithABadPartsLine(t *testing.T) {
	for name, parts := range map[string]string{"missing part": "go cobol", "another stack": "go other"} {
		p := newProject(t)
		bad := fstest.MapFS{
			"base.md":        {Data: []byte("# Base\n")},
			"lang/go.md":     {Data: []byte("# Go\n")},
			"stack/other.md": {Data: []byte("<!-- parts: go -->\n# Other\n")},
			"stack/spa.md":   {Data: []byte("<!-- parts: " + parts + " -->\n# SPA\n")},
		}
		code, out := p.run(bad, "v0.0.1", "init", "spa")
		if code != 1 || !strings.Contains(out, "spa") {
			t.Errorf("%s: exit %d\n%s", name, code, out)
		}
		if p.exists("AGENTS.md") {
			t.Errorf("%s: AGENTS.md was written", name)
		}
	}
}

func TestHelpAndVersionSpellings(t *testing.T) {
	p := newProject(t)
	for _, arg := range []string{"-v", "-V", "--version", "version"} {
		if code, out := p.run(fsV1, "v0.0.1", arg); code != 0 || out != "base v0.0.1\n" {
			t.Errorf("base %s: exit %d, output %q", arg, code, out)
		}
	}
	for _, args := range [][]string{{"-h"}, {"--help"}, {"-?"}, {"?"}, {"help"}, {"add", "--help"}, {"init", "go", "-h"}, {"help", "add"}} {
		code, out := p.run(fsV1, "v0.0.1", args...)
		if code != 0 || !strings.Contains(out, "Usage:") {
			t.Errorf("base %v: exit %d\n%s", args, code, out)
		}
	}
	if p.exists("AGENTS.md") {
		t.Error("asking for help wrote AGENTS.md")
	}
}

func TestUnknownOption(t *testing.T) {
	p := newProject(t)
	for _, args := range [][]string{{"--bogus"}, {"add", "--bogus"}, {"init", "-x", "go"}} {
		code, out := p.run(fsV1, "v0.0.1", args...)
		if code != 2 || !strings.Contains(out, "option") {
			t.Errorf("base %v: exit %d\n%s", args, code, out)
		}
	}
	if p.exists("AGENTS.md") {
		t.Error("an unknown option still wrote AGENTS.md")
	}
}

func TestListInstalledOnly(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV1, "v0.0.1", "init", "go")
	for _, arg := range []string{"installed", "-i", "--installed", "i", "i*", "inst", "inst*", "INSTALLED"} {
		out := p.mustRun(fsV1, "v0.0.1", "list", arg)
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if len(lines) != 2 || !strings.Contains(lines[0], "base") || !strings.Contains(lines[1], "go") || strings.Contains(out, "ui") {
			t.Errorf("list %s:\n%s", arg, out)
		}
	}
	for _, args := range [][]string{{"list", "bogus"}, {"list", "installed", "extra"}, {"status", "-i"}, {"add", "-i", "go"}} {
		if code, out := p.run(fsV1, "v0.0.1", args...); code != 2 {
			t.Errorf("base %v: exit %d\n%s", args, code, out)
		}
	}
	empty := newProject(t)
	if out := empty.mustRun(fsV1, "v0.0.1", "list", "installed"); !strings.Contains(out, "No modules") {
		t.Errorf("nothing installed:\n%s", out)
	}
}

func TestListMarksInstalledModules(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsV1, "v0.0.1", "init", "go")
	for _, bold := range []bool{false, true} {
		var out bytes.Buffer
		app := &App{Modules: fsV1, Version: "v0.0.1", Dir: p.dir, Out: &out, Err: &out, Bold: bold}
		if code := app.Run([]string{"list"}); code != 0 {
			t.Fatalf("exit %d\n%s", code, out.String())
		}
		for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
			isInstalled := strings.Contains(line, "installed v0.0.1")
			if strings.Contains(line, "✓") != isInstalled {
				t.Errorf("check mark wrong on %q", line)
			}
			if strings.Contains(line, "\x1b[1m") != (isInstalled && bold) || strings.Contains(line, "\x1b[0m") != (isInstalled && bold) {
				t.Errorf("bold=%v: wrong on %q", bold, line)
			}
		}
		if !strings.Contains(out.String(), "ui") {
			t.Errorf("list hides what isn't installed:\n%s", out.String())
		}
	}
}
