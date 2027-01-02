// Package cli implements the base command: it installs agent-base modules
// into a project's AGENTS.md and keeps them up to date.
//
// Each module sits in AGENTS.md between two marker lines:
//
//	<!-- base:go v0.0.3 1a2b3c4d5e6f -->
//	...the module's text...
//	<!-- /base:go -->
//
// The opening marker records the version the text came from and a hash of
// it, so a later run can tell the person's edits from base's own text.
// Everything outside the markers belongs to the person and is never changed.
package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Version is set at build time with -ldflags. See BuildVersion.
var Version = "dev"

// BuildVersion returns the version stamped into the binary, or the module
// version when it was installed with "go install".
func BuildVersion() string {
	if Version != "dev" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return Version
}

const (
	agentsFile = "AGENTS.md"
	claudeFile = "CLAUDE.md"
	geminiFile = ".gemini/settings.json"
)

const usage = `base installs agent-base modules into a project's AGENTS.md.

Usage:
  base init [module...]      add the base instructions, plus any modules named
  base add <module...>       add modules; a stack or kit brings the modules it requires
  base remove <module...>    remove modules (--force removes one you edited)
  base list                  show every module, with a check mark on those installed
  base list installed        show only those (also -i, or any start of the word)
  base status                show installed modules and whether they're current
  base diff [module...]      compare installed modules with this version of base
  base upgrade [module...]   update modules you haven't edited (--force updates all)
  base start                 print the directive for starting a new project
  base self-update           replace this program with the latest release
  base version               print the version (also -v, --version)
  base help                  print this (also -h, --help, -?)

self-update is the only command that uses the network.

Run it from the project's root. Text outside the module markers in AGENTS.md
is yours and is never changed.
`

// App runs commands against one project folder.
type App struct {
	Modules fs.FS  // base.md, start.md and the module folders
	Version string // the version this binary installs
	Dir     string // the project root
	Out     io.Writer
	Err     io.Writer

	// Releases is the address releases are published at, and Exe the
	// installed binary. Only self-update uses them.
	Releases string
	Exe      string

	// Bold says Out is a terminal that shows bold text.
	Bold bool
}

type module struct {
	Name  string
	Group string   // "" for base, otherwise the folder it lives in
	Text  string   // without a trailing newline
	Parts []string // the modules a stack or a kit requires, by name

	partFolders []string // the folder each of Parts was named under
	When        string   // for a kit or a skill: the work it applies to
	Extra       []file   // for a skill: the files that come with its SKILL.md
	// Pointer is, for a kit or a skill, the line installed in AGENTS.md. A
	// kit's names its file and, before it, the files of the kits it builds
	// on. A skill's names every file base installs for it.
	Pointer string
}

// file is one file installed outside AGENTS.md. Path is relative to the
// project, with forward slashes. Text has no trailing newline.
type file struct {
	Path, Text string
}

// file is where a kit's or a skill's rules are installed, relative to the
// project.
func (m module) file() string {
	switch m.Group {
	case "kit":
		return kitDir + "/" + m.Name + ".md"
	case "skills":
		return skillDir + "/" + m.Name + "/" + skillFile
	}
	return ""
}

// files are what base installs for a module outside AGENTS.md.
func (m module) files() []file {
	if m.file() == "" {
		return nil
	}
	return append([]file{{m.file(), m.Text}}, m.Extra...)
}

// wanted is the text base installs for a module: its rules, and for a kit
// or a skill its pointer line and its other files as well.
func (m module) wanted() string {
	if m.file() == "" {
		return m.Text
	}
	return m.join(m.Pointer, m.files())
}

// join puts a block's body and the module's files into one text, to be
// hashed and compared. Every file but the rules is headed by its path.
func (m module) join(body string, files []file) string {
	for _, f := range files {
		body += "\n\n"
		if f.Path != m.file() {
			body += "--- " + f.Path + " ---\n"
		}
		body += f.Text
	}
	return body
}

// The project folders that kits and skills are installed into, and the
// file in a skill's folder that holds its rules.
const (
	kitDir    = "agents/kit"
	skillDir  = "agents/skills"
	skillFile = "SKILL.md"
)

// skillPathRe is what the path of a file in a skill's folder may look like.
// A skill's pointer names its files between backticks.
var skillPathRe = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*(/[A-Za-z0-9_-][A-Za-z0-9._-]*)*$`)

// whenRe matches the line of a kit or skill file that says when to read it:
//
//	<!-- when: working on contacts, leads or deals -->
//
// It follows the require line if there is one, and is not installed.
var whenRe = regexp.MustCompile(`^<!-- when: (\S(?:.*\S)?) -->$`)

// partsRe matches the line that named a stack's or kit's modules before the
// require line replaced it. A file that still has one is refused.
var partsRe = regexp.MustCompile(`^<!-- parts: .* -->$`)

// requireRe matches the first line of a stack or kit file, which names the
// modules it brings with it, each by its path:
//
//	<!-- require: lang/php-slim lang/javascript-vue area/postgres -->
//	<!-- require: kit/crm kit/money -->
//
// The line is read by base and is not part of the installed text.
var requireRe = regexp.MustCompile(`^<!-- require: ([a-z0-9][a-z0-9/ -]*) -->$`)

// groups are the module folders, in the order their modules are installed.
var groups = []string{"lang", "stack", "area", "skills", "kit"}

// errUsage marks an error caused by how the command was called.
var errUsage = errors.New("usage")

// Run executes one command and returns the process exit code:
// 0 for success, 1 for a failure, 2 for a mistake in the command line.
func (a *App) Run(args []string) int {
	var force, installedOnly bool
	var rest []string
	for i, arg := range args {
		switch {
		case arg == "-h", arg == "--help", arg == "-?", arg == "?", arg == "help":
			fmt.Fprint(a.Out, usage)
			return 0
		case i == 0 && (arg == "-v" || arg == "-V" || arg == "--version"):
			rest = append(rest, "version")
		case arg == "--force":
			force = true
		case arg == "-i", arg == "--installed":
			installedOnly = true
		case strings.HasPrefix(arg, "-"):
			fmt.Fprintf(a.Err, "base: unknown option %q. Run \"base help\" for the list\n", arg)
			return 2
		default:
			rest = append(rest, arg)
		}
	}
	if len(rest) == 0 {
		fmt.Fprint(a.Err, usage)
		return 2
	}
	cmd, names := rest[0], rest[1:]
	if installedOnly && cmd != "list" {
		fmt.Fprintln(a.Err, "base: -i belongs to \"base list\". Run \"base help\" for the list")
		return 2
	}

	var err error
	switch cmd {
	case "init":
		err = a.add(append([]string{"base"}, names...), true)
	case "add":
		if len(names) == 0 {
			err = fmt.Errorf("%w: name at least one module to add", errUsage)
		} else {
			err = a.add(names, false)
		}
	case "remove":
		if len(names) == 0 {
			err = fmt.Errorf("%w: name at least one module to remove", errUsage)
		} else {
			err = a.remove(names, force)
		}
	case "list":
		// "installed" may be shortened, and a shell that finds no file to
		// match passes i* through as typed.
		word := ""
		if len(names) == 1 {
			word = strings.ToLower(strings.TrimSuffix(names[0], "*"))
		}
		switch {
		case len(names) == 0:
			err = a.list(installedOnly)
		case word != "" && strings.HasPrefix("installed", word):
			err = a.list(true)
		default:
			err = fmt.Errorf("%w: list takes nothing, or \"installed\" to show only what is installed", errUsage)
		}
	case "status":
		err = a.status()
	case "diff":
		err = a.diff(names)
	case "upgrade":
		err = a.upgrade(names, force)
	case "start":
		err = a.start()
	case "self-update":
		err = a.selfUpdate()
	case "version":
		fmt.Fprintf(a.Out, "base %s\n", a.Version)
	default:
		err = fmt.Errorf("%w: unknown command %q. Run \"base help\" for the list", errUsage, cmd)
	}
	if err == nil {
		return 0
	}
	fmt.Fprintf(a.Err, "base: %s\n", strings.TrimPrefix(err.Error(), "usage: "))
	if errors.Is(err, errUsage) {
		return 2
	}
	return 1
}

// --- modules ---------------------------------------------------------------

func (a *App) loadModules() ([]module, error) {
	var mods []module
	paths := map[string]string{}
	load := func(name, group, path string) error {
		b, err := fs.ReadFile(a.Modules, path)
		if err != nil {
			return err
		}
		if other, ok := paths[name]; ok {
			return fmt.Errorf("module name %q is used by both %s and %s", name, other, path)
		}
		paths[name] = path
		m := module{Name: name, Group: group, Text: normalize(string(b))}
		first, rest, _ := strings.Cut(m.Text, "\n")
		first = strings.TrimRight(first, " \t")
		switch require := requireRe.FindStringSubmatch(first); {
		case partsRe.MatchString(first):
			return fmt.Errorf("%s has a parts line. Name the modules it requires by path, as <!-- require: folder/name -->", path)
		case require != nil && group != "stack" && group != "kit":
			return fmt.Errorf("%s has a require line. Only a stack or a kit can have one", path)
		case require != nil:
			for _, want := range strings.Fields(require[1]) {
				folder, bare, ok := strings.Cut(want, "/")
				switch {
				case !ok || bare == "" || strings.Contains(bare, "/") || !slices.Contains(groups, folder):
					return fmt.Errorf("%s %q requires %q, which isn't a module's path. Name it as folder/name, such as kit/money", group, name, want)
				case group == "kit" && folder != "kit":
					return fmt.Errorf("kit %q requires %q, which isn't a kit", name, want)
				case group == "stack" && folder == "stack":
					return fmt.Errorf("stack %q requires another stack: %q", name, want)
				}
				m.Parts = append(m.Parts, bare)
				m.partFolders = append(m.partFolders, folder)
			}
			m.Text = normalize(rest)
		}
		if group == "kit" || group == "skills" {
			first, rest, _ := strings.Cut(m.Text, "\n")
			found := whenRe.FindStringSubmatch(strings.TrimRight(first, " \t"))
			if found == nil {
				return fmt.Errorf("%s %q doesn't say when to read it. Its first line, or the one after its require line, must be <!-- when: ... -->", strings.TrimSuffix(group, "s"), name)
			}
			m.When = found[1]
			m.Text = normalize(rest)
		}
		if group == "skills" {
			if m.Extra, err = a.skillExtra(name); err != nil {
				return err
			}
		}
		mods = append(mods, m)
		return nil
	}
	if err := load("base", "", "base.md"); err != nil {
		return nil, err
	}
	for _, group := range groups {
		entries, err := fs.ReadDir(a.Modules, group)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if group == "skills" {
				if !e.IsDir() {
					return nil, fmt.Errorf("skills/%s isn't in a folder. A skill is skills/<name>/%s", e.Name(), skillFile)
				}
				if err := load(e.Name(), group, group+"/"+e.Name()+"/"+skillFile); err != nil {
					return nil, err
				}
				continue
			}
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			if err := load(strings.TrimSuffix(e.Name(), ".md"), group, group+"/"+e.Name()); err != nil {
				return nil, err
			}
		}
	}
	for _, m := range mods {
		for i, part := range m.Parts {
			want := m.partFolders[i] + "/" + part
			if other, _ := find(mods, part); other.Name == "" || other.Group != m.partFolders[i] {
				return nil, fmt.Errorf("%s %q requires a module that doesn't exist: %s", m.Group, m.Name, want)
			}
		}
	}
	mods, err := kitsAfterTheirParts(mods)
	if err != nil {
		return nil, err
	}
	for i, m := range mods {
		if m.Group == "skills" {
			mods[i].Pointer = skillPointer(m)
		}
		if m.Group != "kit" {
			continue
		}
		var files []string
		for _, name := range withParts(mods, []string{m.Name}) {
			other, _ := find(mods, name)
			if file := "`" + other.file() + "`"; !slices.Contains(files, file) {
				files = append(files, file)
			}
		}
		mods[i].Pointer = fmt.Sprintf("- When %s, read %s before changing anything.", m.When, strings.Join(files, ", then "))
	}
	return mods, nil
}

// skillExtra reads the files that come with a skill's SKILL.md, in the
// order of their paths.
func (a *App) skillExtra(name string) ([]file, error) {
	var out []file
	root := "skills/" + name
	err := fs.WalkDir(a.Modules, root, func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || path == root+"/"+skillFile {
			return err
		}
		rel := strings.TrimPrefix(path, root+"/")
		if !skillPathRe.MatchString(rel) {
			return fmt.Errorf("%s: the path of a skill's file can hold only letters, digits, dots, hyphens and underscores, and no part of it can start with a dot", path)
		}
		b, err := fs.ReadFile(a.Modules, path)
		if err != nil {
			return err
		}
		if !utf8.Valid(b) {
			return fmt.Errorf("%s isn't a text file. base installs only text", path)
		}
		out = append(out, file{skillDir + "/" + name + "/" + rel, normalize(string(b))})
		return nil
	})
	return out, err
}

// skillPointer is a skill's line in AGENTS.md. It names every file, so a
// later version of base can tell which ones this one installed.
func skillPointer(m module) string {
	line := fmt.Sprintf("- When %s, read `%s` before you start.", m.When, m.file())
	if len(m.Extra) == 0 {
		return line
	}
	var paths []string
	for _, f := range m.Extra {
		paths = append(paths, "`"+f.Path+"`")
	}
	return line + " It comes with " + strings.Join(paths, ", ") + "."
}

// kitsAfterTheirParts moves each kit behind the kits it names, so a kit is
// installed below what it builds on. A kit that leads back to itself is an
// error.
func kitsAfterTheirParts(mods []module) ([]module, error) {
	var out []module
	state := map[string]int{} // 1 while the kits a kit requires are being placed, 2 once it is placed
	var place func(m module) error
	place = func(m module) error {
		switch state[m.Name] {
		case 1:
			return fmt.Errorf("kit %q leads back to itself through the kits it requires", m.Name)
		case 2:
			return nil
		}
		state[m.Name] = 1
		for _, part := range m.Parts {
			other, _ := find(mods, part)
			if err := place(other); err != nil {
				return err
			}
		}
		state[m.Name] = 2
		out = append(out, m)
		return nil
	}
	for _, m := range mods {
		if m.Group != "kit" {
			out = append(out, m)
			continue
		}
		if err := place(m); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// withParts puts in front of each module the modules it requires, and theirs.
func withParts(mods []module, wanted []string) []string {
	var out []string
	var add func(name string)
	add = func(name string) {
		m, _ := find(mods, name)
		for _, part := range m.Parts {
			add(part)
		}
		out = append(out, name)
	}
	for _, name := range wanted {
		add(name)
	}
	return out
}

func normalize(text string) string {
	return strings.Trim(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}

func hashOf(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])[:12]
}

func find(mods []module, name string) (module, int) {
	for i, m := range mods {
		if m.Name == name {
			return m, i
		}
	}
	return module{}, len(mods) // unknown modules sort after known ones
}

func names(mods []module) string {
	var out []string
	for _, m := range mods {
		out = append(out, m.Name)
	}
	return strings.Join(out, ", ")
}

// --- AGENTS.md ---------------------------------------------------------------

var (
	openRe  = regexp.MustCompile(`^<!-- base:([a-z0-9][a-z0-9-]*) (\S+) ([0-9a-f]{12}) -->$`)
	closeRe = regexp.MustCompile(`^<!-- /base:([a-z0-9][a-z0-9-]*) -->$`)
)

type block struct {
	Name, Version, Hash string
	Open, Close         int // line indexes of the two markers
}

type doc struct {
	lines    []string
	blocks   []block // in file order
	problems []string
}

func parse(content string) *doc {
	d := &doc{}
	if body := strings.TrimSuffix(content, "\n"); body != "" {
		d.lines = strings.Split(body, "\n")
	}
	var open *block
	seen := map[string]bool{}
	problem := func(line int, format string, args ...any) {
		d.problems = append(d.problems, fmt.Sprintf("line %d: ", line+1)+fmt.Sprintf(format, args...))
	}
	for i, raw := range d.lines {
		line := strings.TrimRight(raw, " \t\r")
		if m := openRe.FindStringSubmatch(line); m != nil {
			switch {
			case open != nil:
				problem(i, "%q starts before %q (line %d) is closed", m[1], open.Name, open.Open+1)
			case seen[m[1]]:
				problem(i, "%q is in the file twice", m[1])
			default:
				open = &block{Name: m[1], Version: m[2], Hash: m[3], Open: i}
			}
		} else if m := closeRe.FindStringSubmatch(line); m != nil {
			if open == nil || open.Name != m[1] {
				problem(i, "closing marker for %q has no opening marker", m[1])
				continue
			}
			open.Close = i
			d.blocks = append(d.blocks, *open)
			seen[open.Name] = true
			open = nil
		} else if strings.HasPrefix(line, "<!-- base:") || strings.HasPrefix(line, "<!-- /base:") {
			problem(i, "this marker isn't in a form base understands")
		}
	}
	if open != nil {
		problem(open.Open, "%q is never closed", open.Name)
	}
	return d
}

func (d *doc) render() string {
	if len(d.lines) == 0 {
		return ""
	}
	return strings.Join(d.lines, "\n") + "\n"
}

func (d *doc) block(name string) (block, bool) {
	for _, b := range d.blocks {
		if b.Name == name {
			return b, true
		}
	}
	return block{}, false
}

func (d *doc) body(b block) string {
	return strings.Join(d.lines[b.Open+1:b.Close], "\n")
}

// blockLines is a module's block in AGENTS.md: its rules, or for a kit or a
// skill the line that points to them. The hash covers everything base
// installs for it.
func blockLines(m module, version string) []string {
	body := m.Text
	if m.file() != "" {
		body = m.Pointer
	}
	lines := []string{fmt.Sprintf("<!-- base:%s %s %s -->", m.Name, version, hashOf(m.wanted()))}
	lines = append(lines, strings.Split(body, "\n")...)
	return append(lines, fmt.Sprintf("<!-- /base:%s -->", m.Name))
}

func splice(lines []string, from, to int, insert ...string) []string {
	out := append([]string{}, lines[:from]...)
	out = append(out, insert...)
	return append(out, lines[to:]...)
}

// insert adds a module's block in module order: before the first installed
// module that sorts after it, else after the last block, else at the top.
func (d *doc) insert(m module, version string, mods []module) *doc {
	_, rank := find(mods, m.Name)
	bl := blockLines(m, version)
	var lines []string
	next := -1
	for i, b := range d.blocks {
		if _, r := find(mods, b.Name); r > rank {
			next = i
			break
		}
	}
	switch {
	case next >= 0:
		at := d.blocks[next].Open
		lines = splice(d.lines, at, at, append(bl, "")...)
	case len(d.blocks) > 0:
		at := d.blocks[len(d.blocks)-1].Close + 1
		lines = splice(d.lines, at, at, append([]string{""}, bl...)...)
	case strings.TrimSpace(strings.Join(d.lines, "")) != "":
		lines = splice(d.lines, 0, 0, append(bl, "")...)
	default:
		lines = bl
	}
	return parse(strings.Join(lines, "\n") + "\n")
}

// delete removes a block and the blank line that separated it from its
// neighbor, so adding a module and removing it leaves the file as it was.
func (d *doc) delete(b block) *doc {
	from, to := b.Open, b.Close+1
	if to < len(d.lines) && strings.TrimSpace(d.lines[to]) == "" {
		to++
	} else if from > 0 && strings.TrimSpace(d.lines[from-1]) == "" {
		from--
	}
	lines := splice(d.lines, from, to)
	if len(lines) == 0 {
		return parse("")
	}
	return parse(strings.Join(lines, "\n") + "\n")
}

func (d *doc) replace(b block, m module, version string) *doc {
	lines := splice(d.lines, b.Open, b.Close+1, blockLines(m, version)...)
	return parse(strings.Join(lines, "\n") + "\n")
}

// --- files -----------------------------------------------------------------

func (a *App) path(name string) string { return filepath.Join(a.Dir, name) }

func (a *App) readFile(name string) (string, bool, error) {
	b, err := os.ReadFile(a.path(name))
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	return string(b), err == nil, err
}

// load reads AGENTS.md. A missing file is an empty document. The document
// is handled with "\n" line endings; save puts the file's own back.
func (a *App) load() (d *doc, original string, err error) {
	original, _, err = a.readFile(agentsFile)
	if err != nil {
		return nil, "", err
	}
	return parse(strings.ReplaceAll(original, "\r\n", "\n")), original, nil
}

// loadForChange is load for commands that write: it refuses a file whose
// markers can't be trusted.
func (a *App) loadForChange() (*doc, string, error) {
	d, original, err := a.load()
	if err != nil {
		return nil, "", err
	}
	if len(d.problems) > 0 {
		return nil, "", fmt.Errorf("%s has module markers base can't follow, so nothing was changed:\n  %s\nFix the markers by hand, then run the command again",
			agentsFile, strings.Join(d.problems, "\n  "))
	}
	return d, original, nil
}

// save writes AGENTS.md if it changed, through a temporary file so a
// failure can't leave it half written.
func (a *App) save(d *doc, original string) error {
	content := d.render()
	if content == strings.ReplaceAll(original, "\r\n", "\n") {
		return nil
	}
	if strings.Contains(original, "\r\n") {
		content = strings.ReplaceAll(content, "\n", "\r\n")
	}
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(a.path(agentsFile)); err == nil {
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(a.Dir, ".AGENTS.md.*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), a.path(agentsFile))
}

// moduleFile reads a file base installs outside AGENTS.md. A missing file
// reads as "".
func (a *App) moduleFile(path string) (text string, exists bool, err error) {
	content, exists, err := a.readFile(filepath.FromSlash(path))
	return normalize(content), exists, err
}

// installedPaths are the files a block's module has in the project. A skill
// may have had other files in the version that installed it, so they are
// read from its pointer. One that names none was edited, and the files of
// this version stand in.
func installedPaths(body string, m module) []string {
	var paths []string
	if m.Group == "skills" {
		folder := skillDir + "/" + m.Name + "/"
		for i, part := range strings.Split(body, "`") {
			rel, ok := strings.CutPrefix(part, folder)
			if i%2 == 1 && ok && skillPathRe.MatchString(rel) && !slices.Contains(paths, part) {
				paths = append(paths, part)
			}
		}
	}
	if len(paths) == 0 {
		for _, f := range m.files() {
			paths = append(paths, f.Path)
		}
	}
	return paths
}

// installed is what the project holds for a module: the block's body, and
// for a kit or a skill its files as well. text is compared with
// module.wanted, and missing names the files that are gone.
func (a *App) installed(d *doc, b block, m module) (text string, files []file, missing []string, err error) {
	body := d.body(b)
	for _, path := range installedPaths(body, m) {
		content, exists, err := a.moduleFile(path)
		if err != nil {
			return "", nil, nil, err
		}
		if !exists {
			missing = append(missing, path)
			continue
		}
		files = append(files, file{path, content})
	}
	return m.join(body, files), files, missing, nil
}

// edited reports whether the person changed what base installed for a
// module. A file that is gone was not edited: missing names it. The hash
// can't be checked without that file, so the ones still there count as
// edited unless they are what this version installs.
func (a *App) edited(d *doc, b block, m module) (edited bool, missing []string, err error) {
	text, files, missing, err := a.installed(d, b, m)
	if err != nil {
		return false, nil, err
	}
	if len(missing) == 0 {
		return hashOf(text) != b.Hash, nil, nil
	}
	if d.body(b) != m.Pointer {
		return true, missing, nil
	}
	for _, f := range files {
		if !slices.Contains(m.files(), f) {
			return true, missing, nil
		}
	}
	return false, missing, nil
}

// notOurs returns the first file base would write for a module that is
// already there with other text, leaving out the paths in ours. It belongs
// to the person.
func (a *App) notOurs(m module, ours []string) (string, error) {
	for _, f := range m.files() {
		if slices.Contains(ours, f.Path) {
			continue
		}
		text, exists, err := a.moduleFile(f.Path)
		if err != nil {
			return "", err
		}
		if exists && text != f.Text {
			return f.Path, nil
		}
	}
	return "", nil
}

// writeModuleFile writes one file, through a temporary file.
func (a *App) writeModuleFile(f file) error {
	path := a.path(filepath.FromSlash(f.Path))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(f.Text + "\n"); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// removeModuleFile deletes a file, then its folders if that emptied them.
func (a *App) removeModuleFile(name string) error {
	path := a.path(filepath.FromSlash(name))
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for dir := filepath.Dir(path); dir != filepath.Clean(a.Dir); dir = filepath.Dir(dir) {
		if os.Remove(dir) != nil { // not empty, or already gone
			break
		}
	}
	return nil
}

// --- commands --------------------------------------------------------------

func (a *App) add(wanted []string, isInit bool) error {
	mods, err := a.loadModules()
	if err != nil {
		return err
	}
	for _, name := range wanted {
		if m, _ := find(mods, name); m.Name == "" {
			return fmt.Errorf("%w: there is no module named %q. Modules: %s", errUsage, name, names(mods))
		}
	}
	d, original, err := a.loadForChange()
	if err != nil {
		return err
	}
	wanted = withParts(mods, wanted)
	for _, name := range wanted {
		m, _ := find(mods, name)
		if _, ok := d.block(name); ok {
			continue
		}
		if path, err := a.notOurs(m, nil); err != nil {
			return err
		} else if path != "" {
			return fmt.Errorf("%s is already there and base didn't write it, so nothing was changed. Move it, then run the command again", path)
		}
	}
	done := map[string]bool{}
	var files []file
	for _, name := range wanted {
		if done[name] {
			continue
		}
		done[name] = true
		if b, ok := d.block(name); ok {
			fmt.Fprintf(a.Out, "%s: already installed (%s)\n", name, b.Version)
			continue
		}
		m, _ := find(mods, name)
		d = d.insert(m, a.Version, mods)
		files = append(files, m.files()...)
		fmt.Fprintf(a.Out, "%s: added %s\n", name, a.Version)
	}
	// The files go first, so a pointer never names a file that isn't there.
	for _, f := range files {
		if err := a.writeModuleFile(f); err != nil {
			return err
		}
	}
	if err := a.save(d, original); err != nil {
		return err
	}
	if _, ok := d.block("base"); !ok {
		fmt.Fprintln(a.Out, "\nThe base instructions aren't installed. To add them: base add base")
	}
	if isInit {
		return a.initClaude()
	}
	return nil
}

// initClaude makes sure Claude Code will read AGENTS.md. It creates
// CLAUDE.md when there is none, and never edits an existing one.
func (a *App) initClaude() error {
	content, exists, err := a.readFile(claudeFile)
	if err != nil {
		return err
	}
	if !exists {
		if err := os.WriteFile(a.path(claudeFile), []byte("@AGENTS.md\n"), 0o644); err != nil {
			return err
		}
		fmt.Fprintf(a.Out, "\nCreated %s, so Claude Code reads %s.\n", claudeFile, agentsFile)
		return nil
	}
	if !importsAgents(content) {
		fmt.Fprintf(a.Out, "\n%s doesn't import %s, so Claude Code won't read it. Add this line to %s:\n\n  @AGENTS.md\n",
			claudeFile, agentsFile, claudeFile)
	}
	return nil
}

func importsAgents(claude string) bool {
	for _, line := range strings.Split(claude, "\n") {
		if strings.TrimSpace(line) == "@AGENTS.md" {
			return true
		}
	}
	return false
}

func (a *App) remove(wanted []string, force bool) error {
	mods, err := a.loadModules()
	if err != nil {
		return err
	}
	d, original, err := a.loadForChange()
	if err != nil {
		return err
	}
	for _, name := range wanted {
		b, ok := d.block(name)
		if !ok {
			return fmt.Errorf("%s isn't installed, so nothing was changed", name)
		}
		m, _ := find(mods, name)
		edited, _, err := a.edited(d, b, m)
		if err != nil {
			return err
		}
		if edited && !force {
			return fmt.Errorf("%s has your edits, so nothing was changed. To see them: base diff %s. To remove it anyway: base remove --force %s", name, name, name)
		}
	}
	var paths []string
	for _, name := range wanted {
		if b, ok := d.block(name); ok {
			m, _ := find(mods, name)
			paths = append(paths, installedPaths(d.body(b), m)...)
			d = d.delete(b)
			fmt.Fprintf(a.Out, "%s: removed\n", name)
		}
	}
	// The pointers go first, so none is left naming a file that is gone.
	if err := a.save(d, original); err != nil {
		return err
	}
	for _, path := range paths {
		if err := a.removeModuleFile(path); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) list(installedOnly bool) error {
	mods, err := a.loadModules()
	if err != nil {
		return err
	}
	d, _, err := a.load()
	if err != nil {
		return err
	}
	shown := 0
	for _, m := range mods {
		group := m.Group
		if group == "" {
			group = "-"
		}
		mark, state := " ", ""
		b, installed := d.block(m.Name)
		if installed {
			mark, state = "✓", "installed "+b.Version
		} else if installedOnly {
			continue
		}
		if len(m.Parts) > 0 {
			state = strings.TrimSpace("with " + strings.Join(m.Parts, ", ") + "  " + state)
		}
		line := strings.TrimRight(fmt.Sprintf("%s %-16s %-6s %s", mark, m.Name, group, state), " ")
		if installed && a.Bold {
			line = "\x1b[1m" + line + "\x1b[0m"
		}
		fmt.Fprintln(a.Out, line)
		shown++
	}
	if shown == 0 {
		fmt.Fprintln(a.Out, "No modules are installed here. Run \"base init\" to start.")
	}
	return nil
}

// state describes one installed module against this version of base.
func (a *App) state(d *doc, b block, mods []module) (string, error) {
	m, _ := find(mods, b.Name)
	if m.Name == "" {
		return "not in this version of base", nil
	}
	edited, missing, err := a.edited(d, b, m)
	if err != nil {
		return "", err
	}
	state := ""
	switch {
	case newer(b.Version, a.Version):
		return fmt.Sprintf("installed by a newer base (%s). Update base", b.Version), nil
	case edited && hashOf(m.wanted()) != b.Hash:
		state = "edited, update available"
	case edited:
		state = "edited"
	case hashOf(m.wanted()) == b.Hash:
		state = "current"
	default:
		state = "update available"
	}
	if len(missing) > 0 {
		force := ""
		if edited {
			force = "--force "
		}
		state = fmt.Sprintf("%s is missing. To put it back: base upgrade %s%s", strings.Join(missing, ", "), force, m.Name)
	}
	return state, nil
}

func (a *App) status() error {
	mods, err := a.loadModules()
	if err != nil {
		return err
	}
	d, _, err := a.load()
	if err != nil {
		return err
	}
	if len(d.blocks) == 0 && len(d.problems) == 0 {
		fmt.Fprintf(a.Out, "No agent-base modules in %s. To add the base instructions: base init\n", agentsFile)
		return nil
	}
	total := 0
	for _, b := range d.blocks {
		total += b.Close - b.Open - 1
		state, err := a.state(d, b, mods)
		if err != nil {
			return err
		}
		fmt.Fprintf(a.Out, "  %-16s %-10s %s\n", b.Name, b.Version, state)
	}
	fmt.Fprintf(a.Out, "\nModule text: %d lines. This is base %s.\n", total, a.Version)

	fmt.Fprintln(a.Out, "\nAgents:")
	fmt.Fprintf(a.Out, "  Codex, Grok   read %s on their own\n", agentsFile)
	claude, _, err := a.readFile(claudeFile)
	if err != nil {
		return err
	}
	if importsAgents(claude) {
		fmt.Fprintf(a.Out, "  Claude Code   %s imports %s\n", claudeFile, agentsFile)
	} else {
		fmt.Fprintf(a.Out, "  Claude Code   won't read it: add the line @AGENTS.md to %s\n", claudeFile)
	}
	gemini, _, err := a.readFile(geminiFile)
	if err != nil {
		return err
	}
	if strings.Contains(gemini, `"AGENTS.md"`) {
		fmt.Fprintf(a.Out, "  Gemini CLI    %s names %s\n", geminiFile, agentsFile)
	} else {
		fmt.Fprintf(a.Out, "  Gemini CLI    won't read it unless context.fileName in %s names %s\n", geminiFile, agentsFile)
	}

	if len(d.problems) > 0 {
		return fmt.Errorf("%s has module markers base can't follow:\n  %s", agentsFile, strings.Join(d.problems, "\n  "))
	}
	return nil
}

// targets returns the installed blocks a command applies to: the ones
// named, or all of them.
func targets(d *doc, wanted []string) ([]string, error) {
	if len(wanted) == 0 {
		for _, b := range d.blocks {
			wanted = append(wanted, b.Name)
		}
		return wanted, nil
	}
	for _, name := range wanted {
		if _, ok := d.block(name); !ok {
			return nil, fmt.Errorf("%s isn't installed", name)
		}
	}
	return wanted, nil
}

func (a *App) upgrade(wanted []string, force bool) error {
	mods, err := a.loadModules()
	if err != nil {
		return err
	}
	d, original, err := a.loadForChange()
	if err != nil {
		return err
	}
	wanted, err = targets(d, wanted)
	if err != nil {
		return err
	}
	quiet := true
	var files []file
	var dropped []string
	for _, name := range wanted {
		b, _ := d.block(name)
		m, _ := find(mods, name)
		edited, missing, err := a.edited(d, b, m)
		if err != nil {
			return err
		}
		had := installedPaths(d.body(b), m)
		inTheWay, err := a.notOurs(m, had)
		if err != nil {
			return err
		}
		switch {
		case m.Name == "":
			fmt.Fprintf(a.Out, "%s: kept. It isn't in this version of base\n", name)
		case newer(b.Version, a.Version):
			fmt.Fprintf(a.Out, "%s: kept. It was installed by a newer base (%s). Update base\n", name, b.Version)
		case edited && !force:
			fmt.Fprintf(a.Out, "%s: kept. You edited it. To see the difference: base diff %s\n", name, name)
		case !edited && len(missing) == 0 && hashOf(m.wanted()) == b.Hash:
			continue
		case inTheWay != "" && !force:
			fmt.Fprintf(a.Out, "%s: kept. %s is already there and base didn't write it. Move it, then run the command again\n", name, inTheWay)
		default:
			d = d.replace(b, m, a.Version)
			files = append(files, m.files()...)
			for _, path := range had {
				if !slices.ContainsFunc(m.files(), func(f file) bool { return f.Path == path }) {
					dropped = append(dropped, path)
				}
			}
			if len(missing) > 0 && hashOf(m.wanted()) == b.Hash {
				fmt.Fprintf(a.Out, "%s: put %s back\n", name, strings.Join(missing, ", "))
			} else {
				fmt.Fprintf(a.Out, "%s: %s -> %s\n", name, b.Version, a.Version)
			}
		}
		quiet = false
	}
	if quiet {
		fmt.Fprintln(a.Out, "Already up to date.")
	}
	for _, f := range files {
		if err := a.writeModuleFile(f); err != nil {
			return err
		}
	}
	if err := a.save(d, original); err != nil {
		return err
	}
	// Files this version no longer has go last, once no pointer names them.
	for _, path := range dropped {
		if err := a.removeModuleFile(path); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) diff(wanted []string) error {
	mods, err := a.loadModules()
	if err != nil {
		return err
	}
	d, _, err := a.load()
	if err != nil {
		return err
	}
	if len(d.problems) > 0 {
		return fmt.Errorf("%s has module markers base can't follow:\n  %s", agentsFile, strings.Join(d.problems, "\n  "))
	}
	wanted, err = targets(d, wanted)
	if err != nil {
		return err
	}
	same := true
	for _, name := range wanted {
		b, _ := d.block(name)
		m, _ := find(mods, name)
		if m.Name == "" {
			continue
		}
		have, _, _, err := a.installed(d, b, m)
		if err != nil {
			return err
		}
		if have == m.wanted() {
			continue
		}
		same = false
		where := agentsFile
		for _, f := range m.files() {
			where += " and " + f.Path
		}
		fmt.Fprintf(a.Out, "%s: \"-\" lines are in your %s, \"+\" lines are in base %s\n", name, where, a.Version)
		for _, line := range diffLines(strings.Split(have, "\n"), strings.Split(m.wanted(), "\n")) {
			fmt.Fprintln(a.Out, line)
		}
		fmt.Fprintln(a.Out)
	}
	if same {
		fmt.Fprintln(a.Out, "No differences.")
	}
	return nil
}

func (a *App) start() error {
	b, err := fs.ReadFile(a.Modules, "start.md")
	if err != nil {
		return err
	}
	_, err = a.Out.Write(b)
	return err
}

// --- helpers ---------------------------------------------------------------

// newer reports whether version a is later than b. Versions that aren't
// in the form v1.2.3 are never treated as newer.
func newer(a, b string) bool {
	pa, okA := parseVersion(a)
	pb, okB := parseVersion(b)
	if !okA || !okB {
		return false
	}
	for i := range pa {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parseVersion(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if !strings.HasPrefix(v, "v") || len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// diffLines returns a line-by-line comparison of a and b: shared lines
// prefixed with two spaces, lines only in a with "- ", only in b with "+ ".
func diffLines(a, b []string) []string {
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out []string
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			out = append(out, "  "+a[i])
			i, j = i+1, j+1
		case lcs[i+1][j] >= lcs[i][j+1]:
			out = append(out, "- "+a[i])
			i++
		default:
			out = append(out, "+ "+b[j])
			j++
		}
	}
	for ; i < len(a); i++ {
		out = append(out, "- "+a[i])
	}
	for ; j < len(b); j++ {
		out = append(out, "+ "+b[j])
	}
	return out
}
