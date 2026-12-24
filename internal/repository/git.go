package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Operation struct {
	PreviewID     int64    `json:"-"`
	Stage         *Stage   `json:"stage,omitempty"`
	Agent         string   `json:"-"`
	Change        string   `json:"-"`
	Note          string   `json:"-"`
	CodexReady    bool     `json:"codexReady,omitempty"`
	DeepSeekReady bool     `json:"deepSeekReady,omitempty"`
	Directory     string   `json:"-"`
	Confirm       bool     `json:"confirm"`
	Action        string   `json:"action"`
	Branch        string   `json:"branch"`
	Head          string   `json:"head"`
	Name          string   `json:"name"`
	Email         string   `json:"email"`
	Message       string   `json:"message"`
	Paths         []string `json:"paths"`
	Remote        string   `json:"remote"`
	URL           string   `json:"url"`
	Username      string   `json:"username"`
	Token         string   `json:"token"`
}
type File struct {
	Path string `json:"path"`
	Code string `json:"code"`
}
type Remote struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Ahead  int    `json:"ahead"`
	Behind int    `json:"behind"`
	Known  bool   `json:"known"`
}
type TestReport struct {
	Status     string `json:"status"`
	Package    string `json:"package,omitempty"`
	DurationMS int64  `json:"durationMs"`
	Output     string `json:"output,omitempty"`
}

type Result struct {
	Tests    *TestReport   `json:"tests,omitempty"`
	Preview  *Preview      `json:"preview,omitempty"`
	Task     int64         `json:"task,omitempty"`
	Project  *ProjectCheck `json:"project,omitempty"`
	Branches []string      `json:"branches"`
	Error    string        `json:"error,omitempty"`
	Branch   string        `json:"branch"`
	Head     string        `json:"head"`
	Files    []File        `json:"files"`
	Remotes  []Remote      `json:"remotes"`
	Diff     string        `json:"diff,omitempty"`
	Notice   string        `json:"notice,omitempty"`
}

func failure(msg string) Result { return Result{Error: msg} }

// Directory is supplied solely by the catalog, separate from the public request.
func (cfg Config) Run(op Operation) Result {
	if cfg.Socket == "" {
		return cfg.runLocal(op)
	}
	c, err := net.DialTimeout("unix", cfg.Socket, 5*time.Second)
	if err != nil {
		return failure(unavailable.Error())
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(100 * time.Second))
	if json.NewEncoder(c).Encode(workerRequest{Request: Request{Folder: op.Directory}, Gitea: cfg.Gitea, Operation: &op}) != nil {
		return failure(unavailable.Error())
	}
	var result Result
	if json.NewDecoder(io.LimitReader(c, 8<<20)).Decode(&result) != nil {
		return failure(unavailable.Error())
	}
	return result
}

type checkout struct {
	ctx  context.Context
	cfg  Config
	path string
}
type limited struct {
	data     bytes.Buffer
	overflow bool
}

func (b *limited) Write(p []byte) (int, error) {
	n := len(p)
	if remaining := (512 << 10) - b.data.Len(); remaining < n {
		p = p[:remaining]
		b.overflow = true
	}
	b.data.Write(p)
	return n, nil
}

func (g checkout) command(auth Request, args ...string) (string, error) {
	flags, env, _, closeTransport, err := g.cfg.transport(g.ctx, auth, len(args) > 0 && args[0] == "push")
	if err != nil {
		return "", err
	}
	defer closeTransport()
	flags = append(flags, "--literal-pathspecs", "-c", "core.hooksPath="+os.DevNull, "-c", "core.fsmonitor=false", "-c", "commit.gpgSign=false", "-c", "gc.auto=0", "-c", "submodule.recurse=false")
	cmd := exec.CommandContext(g.ctx, "git", append(flags, args...)...)
	cmd.Env = append(env, "GIT_PAGER=cat", "GIT_NO_REPLACE_OBJECTS=1", "GIT_ATTR_NOSYSTEM=1", "LC_ALL=C")
	cmd.Dir = g.path
	cmd.WaitDelay = time.Second
	var output limited
	cmd.Stdout = &output
	err = cmd.Run()
	if output.overflow {
		return "", errors.New("output limit")
	}
	return output.data.String(), err
}
func (g checkout) git(args ...string) (string, error) { return g.command(Request{}, args...) }

// Refuse local configuration that can redirect credentials or execute helpers.
var safeKey = regexp.MustCompile(`^(core\.(repositoryformatversion|filemode|bare|logallrefupdates|ignorecase|precomposeunicode|autocrlf|eol|symlinks|longpaths|protectntfs|protecthfs|abbrev|quotepath)|remote\.[a-z0-9_][a-z0-9._-]*\.(url|fetch|tagopt)|branch\..+\.(remote|merge|rebase|description|vscode-merge-base)|user\.(name|email)|pull\.(ff|rebase)|push\.default|init\.defaultbranch|gui\.(wmstate|geometry))$`)

func (g checkout) verify() error {
	bad := errors.New("Select a regular Git checkout with a standard local configuration and no custom helpers, URL rewrites or merge in progress.")
	for _, p := range []string{".git", ".git/config", ".git/objects", ".git/refs"} {
		info, err := os.Lstat(filepath.Join(g.path, p))
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return bad
		}
		if p == ".git/config" {
			if !info.Mode().IsRegular() {
				return bad
			}
		} else if !info.IsDir() {
			return bad
		}
	}
	for _, p := range []string{"commondir", "config.worktree", "MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-apply", "rebase-merge", "sequencer", "index.lock"} {
		if _, err := os.Lstat(filepath.Join(g.path, ".git", p)); !os.IsNotExist(err) {
			return bad
		}
	}
	keys, err := g.git("config", "--file", ".git/config", "--no-includes", "-z", "--name-only", "--list")
	if err != nil {
		return bad
	}
	for _, k := range split(keys) {
		if !safeKey.MatchString(strings.ToLower(k)) {
			return bad
		}
	}
	root, err := g.git("rev-parse", "--show-toplevel")
	if err != nil || filepath.Clean(strings.TrimSuffix(root, "\n")) != g.path {
		return bad
	}
	return nil
}
func split(v string) []string {
	if v == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(v, "\x00"), "\x00")
}
func (g checkout) snapshot() Result {
	r := Result{Files: []File{}, Remotes: []Remote{}}
	branch, e := g.git("symbolic-ref", "--quiet", "--short", "HEAD")
	r.Branch = strings.TrimSuffix(branch, "\n")
	if e != nil || strings.HasPrefix(r.Branch, "-") {
		return failure("Check out a named branch first.")
	}
	branches, err := g.git("for-each-ref", "--format=%(refname:lstrip=2)", "refs/heads/")
	if err != nil {
		return failure("Cannot list local branches.")
	}
	r.Branches = strings.Fields(branches)
	head, _ := g.git("rev-parse", "--verify", "HEAD")
	r.Head = strings.TrimSpace(head)
	status, e := g.git("status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=all", "--ignore-submodules=all")
	if e != nil || !utf8.ValidString(status) {
		return failure("Cannot read status. Check file names and the size of the change set.")
	}
	for _, entry := range split(status) {
		if len(entry) < 4 || len(r.Files) >= 2000 {
			return failure("Too many changes. Limit the checkout to 2000 changed files.")
		}
		code := entry[:2]
		if strings.Contains(code, "U") || code == "AA" || code == "DD" {
			return failure("Resolve Git conflicts before continuing.")
		}
		r.Files = append(r.Files, File{Path: entry[3:], Code: code})
	}
	remotes, err := g.git("remote")
	if err != nil {
		return failure("Cannot list remotes.")
	}
	for _, name := range strings.Fields(remotes) {
		if !ValidName(name) {
			continue
		}
		raw, err := g.git("config", "--local", "--get-all", "remote."+name+".url")
		remote := Remote{Name: name}
		req := Request{Source: strings.TrimSuffix(raw, "\n")}
		if err == nil && !strings.Contains(req.Source, "\n") && g.cfg.Normalize(&req) == nil {
			remote.URL = req.Source
			counts, _ := g.git("rev-list", "--left-right", "--count", "HEAD...refs/remotes/"+name+"/"+r.Branch)
			if parts := strings.Fields(counts); len(parts) == 2 {
				remote.Known = true
				remote.Ahead, _ = strconv.Atoi(parts[0])
				remote.Behind, _ = strconv.Atoi(parts[1])
			}
		}
		r.Remotes = append(r.Remotes, remote)
	}
	return r
}
func (cfg Config) runLocal(op Operation) Result {
	path := op.Directory
	resolved, err := filepath.EvalSymlinks(path)
	rel, relErr := filepath.Rel(cfg.Root, path)
	if cfg.Root == "" || cfg.Check() != nil || err != nil || resolved != path || relErr != nil || rel == "." || !filepath.IsLocal(rel) {
		return failure("Invalid workspace path.")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	g := checkout{ctx, cfg, path}
	if e := g.verify(); e != nil {
		return failure(e.Error())
	}
	state := g.snapshot()
	if strings.HasPrefix(op.Action, "openspec-") && state.Error == "" {
		if op.Action != "openspec-status" && (op.Head != state.Head || op.Branch != state.Branch) {
			return failure("Branch or HEAD changed. Refresh the project first.")
		}
		var result Result
		switch op.Action {
		case "openspec-identity":
			if !op.Confirm {
				return failure("Confirm the local Git identity.")
			}
			if err := g.setAuthor(); err != nil {
				return failure(err.Error())
			}
			result = g.inspectProject()
		case "openspec-status":
			result = g.inspectProject()
		case "openspec-write":
			result = g.writeStage(op)
		default:
			result = g.workbench(op)
		}
		result.Head = state.Head
		result.Branch = state.Branch
		return result
	}
	if state.Error != "" || op.Action == "status" {
		return state
	}
	if op.Head != state.Head || op.Branch != state.Branch {
		return failure("Branch or HEAD changed. Refresh Git status first.")
	}
	if op.Action == "diff" || op.Action == "commit" {
		if len(op.Paths) == 0 || len(op.Paths) > 500 {
			return failure("Choose 1 to 500 changed files.")
		}
		files := map[string]string{}
		for _, f := range state.Files {
			files[f.Path] = f.Code
		}
		var fresh []string
		for _, p := range op.Paths {
			code, ok := files[p]
			if !ok || !filepath.IsLocal(p) {
				return failure("File list changed. Refresh Git status.")
			}
			delete(files, p)
			if code == "??" {
				fresh = append(fresh, p)
			}
		}
		if op.Action == "diff" {
			if len(op.Paths) != 1 {
				return failure("Choose one file to inspect.")
			}
			return g.diff(state, op.Paths[0], len(fresh) > 0)
		}
		if e := g.commit(op, fresh); e != nil {
			return failure(e.Error())
		}
	} else if op.Action == "switch" {
		if len(state.Files) != 0 || !slices.Contains(state.Branches, op.Name) || strings.HasPrefix(op.Name, "-") {
			return failure("Choose a local branch with a clean working tree.")
		}
		if _, err := g.git("switch", "--no-guess", "--", op.Name); err != nil {
			return failure("Cannot switch to the selected branch.")
		}
	} else if op.Action == "branch" {
		if op.Name == "" || len(op.Name) > 180 || strings.HasPrefix(op.Name, "-") || strings.ContainsAny(op.Name, "\x00\n\r") {
			return failure("Invalid branch name.")
		}
		if _, err := g.git("check-ref-format", "refs/heads/"+op.Name); err != nil {
			return failure("Invalid branch name.")
		}
		if _, err := g.git("switch", "-c", op.Name); err != nil {
			return failure("Could not create branch. Check that the name is unused and HEAD exists.")
		}
	} else if op.Action == "addRemote" {
		req := Request{Source: op.URL}
		if !ValidName(op.Remote) || cfg.Normalize(&req) != nil {
			return failure("Use a new remote name and a clean GitHub, GitLab.com or configured Gitea URL.")
		}
		if _, err := g.git("remote", "add", op.Remote, req.Source); err != nil {
			return failure("Cannot add remote. Choose an unused name.")
		}
	} else if op.Action == "pull" || op.Action == "push" {
		if err := g.sync(state, op); err != nil {
			return failure(err.Error())
		}
	} else {
		return failure("Unknown Git operation.")
	}
	updated := g.snapshot()
	if updated.Error != "" {
		return failure("Operation finished. Refresh status before retrying.")
	}
	updated.Notice = map[string]string{"switch": "Branch switched.", "commit": "Commit created.", "branch": "Branch created and checked out.", "pull": "Branch is up to date.", "push": "Push completed.", "addRemote": "Remote added."}[op.Action]
	return updated
}

func (g checkout) diff(state Result, path string, newFile bool) Result {
	args := []string{"diff", "--no-color", "--no-ext-diff", "--no-textconv", "--no-renames"}
	if newFile || state.Head == "" {
		args = append(args, "--no-index", "--", os.DevNull, path)
	} else {
		args = append(args, "HEAD", "--", path)
	}
	text, e := g.git(args...)
	var code *exec.ExitError
	if e != nil && !(errors.As(e, &code) && code.ExitCode() == 1 && text != "") {
		return failure("Cannot preview this change. Diff limit is 512 KiB.")
	}
	if text == "" {
		text = "No working tree differences against HEAD. Check the index."
	}
	return Result{Diff: text}
}
func (g checkout) commit(op Operation, fresh []string) error {
	for _, v := range []string{op.Name, op.Email} {
		if strings.TrimSpace(v) == "" || len(v) > 200 || strings.ContainsAny(v, "<>\r\n\x00") {
			return errors.New("Enter a valid author name and email.")
		}
	}
	if !strings.Contains(op.Email, "@") || strings.TrimSpace(op.Message) == "" || len(op.Message) > 8000 || strings.ContainsRune(op.Message, 0) {
		return errors.New("Enter an author email and commit message.")
	}
	if len(fresh) > 0 {
		if _, e := g.git(append([]string{"add", "--intent-to-add", "--"}, fresh...)...); e != nil {
			return errors.New("Could not prepare new files. Review the index.")
		}
	}
	args := []string{"-c", "user.name=" + op.Name, "-c", "user.email=" + op.Email, "commit", "--only", "--no-verify", "-m", op.Message, "--"}
	if _, e := g.git(append(args, op.Paths...)...); e != nil {
		return errors.New("Commit failed. Check the selected file contents and index before retrying.")
	}
	return nil
}
func (g checkout) sync(state Result, op Operation) error {
	var url string
	for _, v := range state.Remotes {
		if v.Name == op.Remote {
			url = v.URL
		}
	}
	req := Request{Source: url, Username: op.Username, Token: op.Token}
	if url == "" || url != op.URL || g.cfg.Normalize(&req) != nil {
		return errors.New("Check the selected remote, username and token. Refresh if the URL changed.")
	}
	ref := "refs/heads/" + state.Branch
	tracking := "refs/remotes/" + op.Remote + "/" + state.Branch
	if op.Action == "pull" {
		if len(state.Files) > 0 {
			return errors.New("Commit or move local changes before pulling.")
		}
		if _, e := g.command(req, "fetch", "--no-tags", "--no-recurse-submodules", req.Source, ref+":"+tracking); e != nil {
			return errors.New("Fetch failed. Check branch, connection and read permissions.")
		}
		if _, e := g.git("merge", "--ff-only", "--no-edit", tracking); e != nil {
			return errors.New("Cannot fast-forward. Check for diverging history or conflicting local files.")
		}
		return nil
	}
	if state.Head == "" || op.Token == "" || !op.Confirm {
		return errors.New("Confirm the branch and provide a write token before pushing.")
	}
	if _, e := g.command(req, "push", "--porcelain", "--no-verify", "--recurse-submodules=no", req.Source, state.Head+":"+ref); e != nil {
		return errors.New("Push failed or was rejected. Check connectivity, write access, branch protection and remote changes. Refresh before retrying.")
	}
	if _, e := g.git("update-ref", tracking, state.Head); e != nil {
		return errors.New("Push succeeded but the local tracking ref could not be updated.")
	}
	return nil
}
