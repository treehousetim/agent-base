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
//  - skills: a skill's folder must be installed whole, with only a
//    pointer line in AGENTS.md, after the areas and before the kits; a
//    skill outside a folder, with no SKILL.md, that doesn't say when to
//    read it, with a file that isn't text or has an unsafe path, is an
//    error; a file base didn't write must never be overwritten, on add
//    or when an upgrade brings a new file; upgrade must delete a file the
//    new version dropped, restore a missing one, and keep an edit to any
//    of them, even while another is missing; remove must leave the
//    person's own files in the folder.
//  - stacks: a stack must bring the modules it requires; one already
//    installed is left alone; the require line must not be installed; a
//    stack names each by path, as lang/go; a stack that names
//    a missing module, another stack, a module under the wrong folder or
//    one with no folder, or that has a parts line, is an error.
//  - kits: a kit must bring the kits it names, and theirs; a kit must
//    sit after every kit it names, whatever the file names sort as; a kit
//    that names a missing module, a module that isn't a kit, itself, or
//    a kit that leads back to it is an error; a kit names them by
//    path in a require line, as kit/crm; a name with no folder, or a
//    parts line in a kit, is an error.
//  - kit files: a kit's rules must go into a file of their own and only
//    a pointer line into AGENTS.md; a file base didn't write must never
//    be overwritten or deleted; an edited or missing kit file must show
//    in status; remove must take the file and its empty folders with it;
//    upgrade must rewrite the file, restore a missing one and keep an
//    edited one; a kit that doesn't say when to read it is an error.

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
	if code := app.Run([]string{"init", "ui", "spa-php", "spa-go", "typescript", "security", "lean-project"}); code != 0 {
		t.Fatalf("exit %d\n%s", code, out.String())
	}
	if got := headings(p.read("AGENTS.md")); strings.Join(got, ",") != "base,go,javascript-vue,php-slim,typescript,spa-go,spa-php,postgres,security,ui,lean-project" {
		t.Errorf("blocks = %v", got)
	}
	for _, name := range []string{"SKILL.md", "agent-size.py"} {
		if !p.exists("agents/skills/lean-project/" + name) {
			t.Errorf("agents/skills/lean-project/%s wasn't written", name)
		}
	}
}

// skillFS is a base with one area, one kit and the skill "team", whose
// folder holds the files given.
func skillFS(files map[string]string) fstest.MapFS {
	modules := fstest.MapFS{
		"base.md":    {Data: []byte("# Base\n\n- Be careful.\n")},
		"area/ui.md": {Data: []byte("# UI\n\n- No emoji.\n")},
		"kit/crm.md": {Data: []byte("<!-- when: working on companies -->\n# CRM\n\n- A company has a name.\n")},
	}
	for name, text := range files {
		modules["skills/team/"+name] = &fstest.MapFile{Data: []byte(text)}
	}
	return modules
}

const (
	teamV1 = "<!-- when: working as a team -->\n# Team\n\n- One lead.\n"
	teamV2 = "<!-- when: working as a team -->\n# Team\n\n- One lead.\n- Two workers.\n"
)

var fsSkill = skillFS(map[string]string{"SKILL.md": teamV1, "size.py": "print(1)\n", "lib/old.py": "OLD = 1\n"})

// fsSkillV2 changes the rules, keeps size.py, drops lib/old.py and adds
// new.py.
var fsSkillV2 = skillFS(map[string]string{"SKILL.md": teamV2, "size.py": "print(1)\n", "new.py": "NEW = 1\n"})

func TestSkillInstallsItsFolder(t *testing.T) {
	p := newProject(t)
	p.write("AGENTS.md", "# Mine\n")
	p.mustRun(fsSkill, "v0.0.1", "add", "crm", "team", "ui", "base")

	agents := p.read("AGENTS.md")
	if got := headings(agents); strings.Join(got, ",") != "base,ui,team,crm" {
		t.Errorf("blocks = %v, want base, ui, team, crm", got)
	}
	pointer := "- When working as a team, read `agents/skills/team/SKILL.md` before you start. It comes with `agents/skills/team/lib/old.py`, `agents/skills/team/size.py`.\n<!-- /base:team -->"
	if !strings.Contains(agents, pointer) || strings.Contains(agents, "One lead") {
		t.Errorf("AGENTS.md should hold the pointer and not the rules:\n%s", agents)
	}
	for name, want := range map[string]string{
		"SKILL.md":   "# Team\n\n- One lead.\n",
		"size.py":    "print(1)\n",
		"lib/old.py": "OLD = 1\n",
	} {
		if got := p.read("agents/skills/team/" + name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if out := p.mustRun(fsSkill, "v0.0.1", "status"); strings.Count(out, "current") != 4 {
		t.Errorf("status of a fresh install:\n%s", out)
	}
	if out := p.mustRun(fsSkill, "v0.0.1", "diff"); !strings.Contains(out, "No differences.") {
		t.Errorf("diff of a fresh install:\n%s", out)
	}

	p.mustRun(fsSkill, "v0.0.1", "remove", "crm", "team", "ui", "base")
	if got := p.read("AGENTS.md"); got != "# Mine\n" || p.exists("agents") {
		t.Errorf("remove left something behind: %q", got)
	}
}

func TestSkillNeverOverwritesAFileItDidNotWrite(t *testing.T) {
	p := newProject(t)
	if err := os.MkdirAll(filepath.Join(p.dir, "agents", "skills", "team"), 0o755); err != nil {
		t.Fatal(err)
	}
	p.write("agents/skills/team/size.py", "mine\n")
	code, out := p.run(fsSkill, "v0.0.1", "add", "team")
	if code != 1 || !strings.Contains(out, "agents/skills/team/size.py") || p.exists("AGENTS.md") || p.exists("agents/skills/team/SKILL.md") {
		t.Errorf("add: exit %d\n%s", code, out)
	}
	if err := os.Remove(filepath.Join(p.dir, "agents", "skills", "team", "size.py")); err != nil {
		t.Fatal(err)
	}

	// The next version brings new.py, where the person has their own.
	p.mustRun(fsSkill, "v0.0.1", "add", "team")
	p.write("agents/skills/team/new.py", "mine\n")
	before := p.read("AGENTS.md")
	out = p.mustRun(fsSkillV2, "v0.0.2", "upgrade")
	if !strings.Contains(out, "team: kept. agents/skills/team/new.py") || p.read("agents/skills/team/new.py") != "mine\n" || p.read("AGENTS.md") != before {
		t.Errorf("upgrade replaced the person's file:\n%s", out)
	}

	// Remove takes base's files and leaves theirs.
	p.mustRun(fsSkill, "v0.0.1", "remove", "team")
	if p.exists("agents/skills/team/SKILL.md") || p.exists("agents/skills/team/lib") || p.read("agents/skills/team/new.py") != "mine\n" {
		t.Errorf("remove took the wrong files")
	}
}

func TestSkillUpgrade(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsSkill, "v0.0.1", "init", "team")
	if out := p.mustRun(fsSkillV2, "v0.0.2", "status"); !regexp.MustCompile(`team +v0\.0\.1 +update available`).MatchString(out) {
		t.Errorf("status doesn't show the update:\n%s", out)
	}
	if out := p.mustRun(fsSkillV2, "v0.0.2", "upgrade"); !strings.Contains(out, "team: v0.0.1 -> v0.0.2") {
		t.Errorf("upgrade output:\n%s", out)
	}
	if got := p.read("agents/skills/team/SKILL.md"); !strings.Contains(got, "Two workers") {
		t.Errorf("SKILL.md = %q", got)
	}
	if !p.exists("agents/skills/team/new.py") || p.exists("agents/skills/team/lib") {
		t.Errorf("upgrade didn't add new.py and delete lib/old.py")
	}
	if out := p.mustRun(fsSkillV2, "v0.0.2", "status"); !regexp.MustCompile(`team +v0\.0\.2 +current`).MatchString(out) {
		t.Errorf("status after the upgrade:\n%s", out)
	}

	// A missing file shows in status, and upgrade puts it back.
	gone := filepath.Join(p.dir, "agents", "skills", "team", "size.py")
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	if out := p.mustRun(fsSkillV2, "v0.0.2", "status"); !strings.Contains(out, "agents/skills/team/size.py is missing. To put it back: base upgrade team") {
		t.Errorf("status doesn't show the missing file:\n%s", out)
	}
	p.mustRun(fsSkillV2, "v0.0.2", "upgrade")
	if !p.exists("agents/skills/team/size.py") {
		t.Errorf("upgrade didn't restore size.py")
	}

	// An edit to one file is kept while another is missing.
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	p.write("agents/skills/team/new.py", "MINE = 1\n")
	if out := p.mustRun(fsSkillV2, "v0.0.2", "upgrade"); !strings.Contains(out, "team: kept") || p.read("agents/skills/team/new.py") != "MINE = 1\n" {
		t.Errorf("upgrade replaced an edited file:\n%s", out)
	}
	if code, out := p.run(fsSkillV2, "v0.0.2", "remove", "team"); code != 1 || !strings.Contains(out, "your edits") {
		t.Errorf("remove of an edited skill: exit %d\n%s", code, out)
	}
	p.mustRun(fsSkillV2, "v0.0.2", "upgrade", "--force")
	if p.read("agents/skills/team/new.py") != "NEW = 1\n" || !p.exists("agents/skills/team/size.py") {
		t.Errorf("upgrade --force didn't put base's files back")
	}
}

func TestBadSkillsAreRefused(t *testing.T) {
	for name, modules := range map[string]fstest.MapFS{
		"no SKILL.md": skillFS(map[string]string{"size.py": "print(1)\n"}),
		"no when":     skillFS(map[string]string{"SKILL.md": "# Team\n"}),
		"not text":    skillFS(map[string]string{"SKILL.md": teamV1, "a.bin": "\xff\xfe"}),
		"bad path":    skillFS(map[string]string{"SKILL.md": teamV1, "a`b.py": "x\n"}),
		"no folder": {
			"base.md":        {Data: []byte("# Base\n")},
			"skills/team.md": {Data: []byte(teamV1)},
		},
	} {
		p := newProject(t)
		if code, out := p.run(modules, "v0.0.1", "init"); code != 1 || !strings.Contains(out, "team") || p.exists("AGENTS.md") {
			t.Errorf("%s: exit %d\n%s", name, code, out)
		}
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
	"stack/spa.md": {Data: []byte("<!-- require: lang/go area/ui -->\n# SPA\n\n- The two halves agree on errors.\n")},
}

func TestStackInstallsWhatItRequires(t *testing.T) {
	p := newProject(t)
	out := p.mustRun(fsStack, "v0.0.1", "init", "spa")

	agents := p.read("AGENTS.md")
	if got := headings(agents); strings.Join(got, ",") != "base,go,spa,ui" {
		t.Errorf("blocks = %v, want base, go, spa, ui", got)
	}
	if strings.Contains(agents, "require:") {
		t.Errorf("the require line was installed:\n%s", agents)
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

func TestStackWithABadRequireLine(t *testing.T) {
	for name, parts := range map[string]string{
		"missing module": "require: lang/go lang/cobol",
		"another stack":  "require: lang/go stack/other",
		"wrong folder":   "require: area/go",
		"no folder":      "require: go",
		"a parts line":   "parts: go",
	} {
		p := newProject(t)
		bad := fstest.MapFS{
			"base.md":        {Data: []byte("# Base\n")},
			"lang/go.md":     {Data: []byte("# Go\n")},
			"stack/other.md": {Data: []byte("<!-- require: lang/go -->\n# Other\n")},
			"stack/spa.md":   {Data: []byte("<!-- " + parts + " -->\n# SPA\n")},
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

var fsKit = fstest.MapFS{
	"base.md":        {Data: []byte("# Base\n\n- Be careful.\n")},
	"lang/go.md":     {Data: []byte("# Go\n\n- Use gofmt.\n")},
	"kit/crm.md":     {Data: []byte("<!-- when: working on people -->\n# CRM\n\n- One record per person.\n")},
	"kit/crm-b2b.md": {Data: []byte("<!-- require: kit/crm -->\n<!-- when: working on companies -->\n# B2B\n\n- The company carries the stage.\n")},
	"kit/bids.md":    {Data: []byte("<!-- require: kit/crm-b2b -->\n<!-- when: working on bids -->\n# Bids\n\n- A bid has a job site.\n")},
}

// fsKitV2 changes the rules of crm.
var fsKitV2 = fstest.MapFS{
	"base.md":        fsKit["base.md"],
	"lang/go.md":     fsKit["lang/go.md"],
	"kit/crm.md":     {Data: []byte("<!-- when: working on people -->\n# CRM\n\n- One record per person.\n- Log every stage change.\n")},
	"kit/crm-b2b.md": fsKit["kit/crm-b2b.md"],
	"kit/bids.md":    fsKit["kit/bids.md"],
}

func TestKitInstallsTheKitsItNames(t *testing.T) {
	p := newProject(t)
	out := p.mustRun(fsKit, "v0.0.1", "init", "crm-b2b")
	agents := p.read("AGENTS.md")
	// crm-b2b.md sorts before crm.md, and must still be installed after it.
	if got := headings(agents); strings.Join(got, ",") != "base,crm,crm-b2b" {
		t.Errorf("blocks = %v, want base, crm, crm-b2b", got)
	}
	for _, name := range []string{"crm: added", "crm-b2b: added"} {
		if !strings.Contains(out, name) {
			t.Errorf("output lacks %q:\n%s", name, out)
		}
	}
	if out := p.mustRun(fsKit, "v0.0.1", "list"); !strings.Contains(out, "with crm") {
		t.Errorf("list doesn't show what the kit names:\n%s", out)
	}
}

func TestKitRulesGoInTheirOwnFile(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsKit, "v0.0.1", "init", "crm-b2b")
	agents := p.read("AGENTS.md")
	for _, absent := range []string{"One record per person", "The company carries the stage", "require:", "when:"} {
		if strings.Contains(agents, absent) {
			t.Errorf("AGENTS.md holds %q:\n%s", absent, agents)
		}
	}
	for _, line := range []string{
		"- When working on people, read `agents/kit/crm.md` before changing anything.\n<!-- /base:crm -->",
		"- When working on companies, read `agents/kit/crm.md`, then `agents/kit/crm-b2b.md` before changing anything.\n<!-- /base:crm-b2b -->",
	} {
		if !strings.Contains(agents, line) {
			t.Errorf("AGENTS.md lacks the pointer %q:\n%s", line, agents)
		}
	}
	if got := p.read("agents/kit/crm.md"); got != "# CRM\n\n- One record per person.\n" {
		t.Errorf("agents/kit/crm.md = %q", got)
	}
	if got := p.read("agents/kit/crm-b2b.md"); got != "# B2B\n\n- The company carries the stage.\n" {
		t.Errorf("agents/kit/crm-b2b.md = %q", got)
	}
	if out := p.mustRun(fsKit, "v0.0.1", "status"); strings.Contains(out, "edited") || strings.Contains(out, "missing") || strings.Count(out, "current") != 3 {
		t.Errorf("status of a fresh install:\n%s", out)
	}
	if out := p.mustRun(fsKit, "v0.0.1", "diff"); !strings.Contains(out, "No differences.") {
		t.Errorf("diff of a fresh install:\n%s", out)
	}
}

func TestKitAddNeverOverwritesAFileItDidNotWrite(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsKit, "v0.0.1", "init")
	before := p.read("AGENTS.md")
	if err := os.MkdirAll(filepath.Join(p.dir, "agents", "kit"), 0o755); err != nil {
		t.Fatal(err)
	}
	p.write("agents/kit/crm.md", "my own notes\n")
	code, out := p.run(fsKit, "v0.0.1", "add", "crm-b2b")
	if code != 1 || !strings.Contains(out, "agents/kit/crm.md") {
		t.Errorf("exit %d\n%s", code, out)
	}
	if p.read("agents/kit/crm.md") != "my own notes\n" || p.read("AGENTS.md") != before || p.exists("agents/kit/crm-b2b.md") {
		t.Errorf("something was written")
	}
}

func TestKitAddThenRemoveRestoresTheProject(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsKit, "v0.0.1", "init", "go")
	before := p.read("AGENTS.md")
	p.mustRun(fsKit, "v0.0.1", "add", "crm-b2b")
	p.mustRun(fsKit, "v0.0.1", "remove", "crm-b2b", "crm")
	if p.read("AGENTS.md") != before {
		t.Errorf("AGENTS.md changed:\n%s", p.read("AGENTS.md"))
	}
	if p.exists("agents") {
		t.Errorf("the agents folder was left behind")
	}
}

func TestKitRemoveKeepsWhatIsNotItsOwn(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsKit, "v0.0.1", "init", "crm")
	p.write("agents/kit/notes.md", "mine\n")
	p.write("agents/kit/crm.md", p.read("agents/kit/crm.md")+"- My own rule.\n")
	before := p.read("AGENTS.md")
	code, out := p.run(fsKit, "v0.0.1", "remove", "crm")
	if code != 1 || !strings.Contains(out, "your edits") {
		t.Errorf("exit %d\n%s", code, out)
	}
	if p.read("AGENTS.md") != before || !p.exists("agents/kit/crm.md") {
		t.Errorf("an edited kit was removed")
	}
	p.mustRun(fsKit, "v0.0.1", "remove", "--force", "crm")
	if p.exists("agents/kit/crm.md") || p.read("agents/kit/notes.md") != "mine\n" {
		t.Errorf("remove --force took the wrong files")
	}
}

func TestKitStatusAndUpgrade(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsKit, "v0.0.1", "init", "crm-b2b")
	if out := p.mustRun(fsKitV2, "v0.0.2", "status"); !regexp.MustCompile(`crm +v0\.0\.1 +update available`).MatchString(out) {
		t.Errorf("status doesn't show the update:\n%s", out)
	}
	if out := p.mustRun(fsKitV2, "v0.0.2", "diff", "crm"); !strings.Contains(out, "+ - Log every stage change.") {
		t.Errorf("diff doesn't show the new rule:\n%s", out)
	}
	out := p.mustRun(fsKitV2, "v0.0.2", "upgrade")
	if !strings.Contains(out, "crm: v0.0.1 -> v0.0.2") || strings.Contains(out, "crm-b2b:") {
		t.Errorf("upgrade output:\n%s", out)
	}
	if got := p.read("agents/kit/crm.md"); got != "# CRM\n\n- One record per person.\n- Log every stage change.\n" {
		t.Errorf("agents/kit/crm.md = %q", got)
	}

	// An edited file is kept, and shows in status and diff.
	p.write("agents/kit/crm-b2b.md", "# B2B\n\n- My rule.\n")
	if out := p.mustRun(fsKitV2, "v0.0.2", "status"); !regexp.MustCompile(`crm-b2b +v0\.0\.1 +edited`).MatchString(out) {
		t.Errorf("status doesn't show the edit:\n%s", out)
	}
	if out := p.mustRun(fsKitV2, "v0.0.2", "diff", "crm-b2b"); !strings.Contains(out, "- - My rule.") {
		t.Errorf("diff doesn't show the edit:\n%s", out)
	}
	if out := p.mustRun(fsKitV2, "v0.0.3", "upgrade"); !strings.Contains(out, "crm-b2b: kept") || p.read("agents/kit/crm-b2b.md") != "# B2B\n\n- My rule.\n" {
		t.Errorf("an edited kit file was replaced:\n%s", out)
	}

	// A missing file shows in status, and upgrade puts it back.
	if err := os.Remove(filepath.Join(p.dir, "agents", "kit", "crm.md")); err != nil {
		t.Fatal(err)
	}
	if out := p.mustRun(fsKitV2, "v0.0.2", "status"); !regexp.MustCompile(`crm +v0\.0\.2 +.*missing`).MatchString(out) {
		t.Errorf("status doesn't show the missing file:\n%s", out)
	}
	p.mustRun(fsKitV2, "v0.0.2", "upgrade", "crm")
	if !p.exists("agents/kit/crm.md") {
		t.Errorf("upgrade didn't restore the missing file")
	}
}

func TestKitMustSayWhenToReadIt(t *testing.T) {
	p := newProject(t)
	bad := fstest.MapFS{
		"base.md":  {Data: []byte("# Base\n")},
		"kit/a.md": {Data: []byte("# A\n")},
	}
	code, out := p.run(bad, "v0.0.1", "init", "a")
	if code != 1 || !strings.Contains(out, "when") || p.exists("AGENTS.md") {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestKitBringsWhatItsKitsName(t *testing.T) {
	p := newProject(t)
	p.mustRun(fsKit, "v0.0.1", "init", "go")
	p.mustRun(fsKit, "v0.0.1", "add", "bids")
	if got := headings(p.read("AGENTS.md")); strings.Join(got, ",") != "base,go,crm,crm-b2b,bids" {
		t.Errorf("blocks = %v, want base, go, crm, crm-b2b, bids", got)
	}
	if out := p.mustRun(fsKit, "v0.0.1", "add", "crm-b2b"); !strings.Contains(out, "crm: already installed") {
		t.Errorf("an installed kit was added again:\n%s", out)
	}
}

func TestKitWithABadRequireLine(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"missing module": {"kit/a.md": "<!-- require: kit/cobol -->\n<!-- when: w -->\n# A\n"},
		"not a kit":      {"kit/a.md": "<!-- require: lang/go -->\n<!-- when: w -->\n# A\n"},
		"itself":         {"kit/a.md": "<!-- require: kit/a -->\n<!-- when: w -->\n# A\n"},
		"a parts line":   {"kit/a.md": "<!-- parts: b -->\n<!-- when: w -->\n# A\n", "kit/b.md": "<!-- when: w -->\n# B\n"},
		"no folder":      {"kit/a.md": "<!-- require: b -->\n<!-- when: w -->\n# A\n", "kit/b.md": "<!-- when: w -->\n# B\n"},
		"a loop": {
			"kit/a.md": "<!-- require: kit/b -->\n<!-- when: w -->\n# A\n",
			"kit/b.md": "<!-- require: kit/c -->\n<!-- when: w -->\n# B\n",
			"kit/c.md": "<!-- require: kit/a -->\n<!-- when: w -->\n# C\n",
		},
	} {
		p := newProject(t)
		bad := fstest.MapFS{
			"base.md":    {Data: []byte("# Base\n")},
			"lang/go.md": {Data: []byte("# Go\n")},
		}
		for path, text := range files {
			bad[path] = &fstest.MapFile{Data: []byte(text)}
		}
		code, out := p.run(bad, "v0.0.1", "init", "a")
		if code != 1 || !strings.Contains(out, "kit") || strings.Contains(out, "when") {
			t.Errorf("%s: exit %d\n%s", name, code, out)
		}
		if p.exists("AGENTS.md") {
			t.Errorf("%s: AGENTS.md was written", name)
		}
	}
}

func TestRealKitsLoad(t *testing.T) {
	p := newProject(t)
	var out bytes.Buffer
	app := &App{Modules: agentbase.Files, Version: "v0.0.1", Dir: p.dir, Out: &out, Err: &out}
	if code := app.Run([]string{"init", "crm-b2b", "crm-b2c"}); code != 0 {
		t.Fatalf("exit %d\n%s", code, out.String())
	}
	if got := headings(p.read("AGENTS.md")); strings.Join(got, ",") != "base,crm,crm-b2b,crm-b2c" {
		t.Errorf("blocks = %v", got)
	}
	for _, name := range []string{"crm", "crm-b2b", "crm-b2c"} {
		if !p.exists("agents/kit/" + name + ".md") {
			t.Errorf("agents/kit/%s.md wasn't written", name)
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
