package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestUpstreamRepoURL(t *testing.T) {
	a := &app{}
	if got := a.upstreamRepoURL(); got != "https://github.com/margbug01/MyDouyin" {
		t.Fatalf("default repo = %q", got)
	}
	for in, want := range map[string]string{
		"margbug01/MyDouyin":            "https://github.com/margbug01/MyDouyin",
		"/margbug01/MyDouyin/":          "https://github.com/margbug01/MyDouyin",
		"github.com/margbug01/MyDouyin": "https://github.com/margbug01/MyDouyin",
		"https://example.com/fork.git":  "https://example.com/fork.git",
		"git@github.com:x/y.git":        "git@github.com:x/y.git",
	} {
		a.upstream.repo = in
		if got := a.upstreamRepoURL(); got != want {
			t.Errorf("upstreamRepoURL(%q) = %q, want %q", in, got, want)
		}
	}
	local := filepath.Join(t.TempDir(), "repo")
	a.upstream.repo = local
	if got := a.upstreamRepoURL(); got != local {
		t.Errorf("upstreamRepoURL(%q) = %q, want the local path", local, got)
	}
}

func TestFindUpstreamSourceDir(t *testing.T) {
	root := t.TempDir()
	deep := filepath.Join(root, "build", "nested")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module douyin\n\ngo 1.27.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := findUpstreamSourceDir(deep); got != root {
		t.Fatalf("findUpstreamSourceDir = %q, want %q", got, root)
	}
	if got := findUpstreamSourceDir(t.TempDir()); got != "" {
		t.Fatalf("findUpstreamSourceDir(no checkout) = %q", got)
	}
}

// upstreamTestRepos makes an upstream checkout with one commit and a local
// clone of it that also has its own commit.
func upstreamTestRepos(t *testing.T) (upstream, local string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	ctx := context.Background()
	base := t.TempDir()
	upstream, local = filepath.Join(base, "upstream"), filepath.Join(base, "local")
	if err := os.MkdirAll(upstream, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init", "-b", "main"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "test"},
	} {
		if _, err := runUserGit(ctx, upstream, args...); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(dir, name, content, msg string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := runUserGit(ctx, dir, "add", "-A"); err != nil {
			t.Fatal(err)
		}
		if _, err := runUserGit(ctx, dir, "commit", "-m", msg); err != nil {
			t.Fatal(err)
		}
	}
	commit(upstream, "a.txt", "a\n", "author: add a")
	if _, err := runUserGit(ctx, base, "clone", upstream, local); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "test"},
	} {
		if _, err := runUserGit(ctx, local, args...); err != nil {
			t.Fatal(err)
		}
	}
	commit(local, "mine.txt", "mine\n", "mine: add mine")
	return upstream, local
}

func TestUpstreamBehindAndMergeKeepsBothSides(t *testing.T) {
	upstream, local := upstreamTestRepos(t)
	ctx := context.Background()
	if err := os.WriteFile(filepath.Join(upstream, "b.txt"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runUserGit(ctx, upstream, "add", "-A"); err != nil {
		t.Fatal(err)
	}
	if _, err := runUserGit(ctx, upstream, "commit", "-m", "author: add b"); err != nil {
		t.Fatal(err)
	}
	behind, subject, err := upstreamBehind(ctx, local, upstream)
	if err != nil {
		t.Fatal(err)
	}
	if behind != 1 || !strings.Contains(subject, "author: add b") {
		t.Fatalf("behind = %d, subject = %q", behind, subject)
	}
	if err := upstreamMerge(ctx, local, upstream); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt", "mine.txt"} {
		if _, err := os.Stat(filepath.Join(local, name)); err != nil {
			t.Errorf("after merge, %s missing: %v", name, err)
		}
	}
	behind, _, err = upstreamBehind(ctx, local, upstream)
	if err != nil || behind != 0 {
		t.Fatalf("after merge behind = %d, err = %v", behind, err)
	}
}

func TestUpstreamMergeConflictAbortsAndKeepsWork(t *testing.T) {
	upstream, local := upstreamTestRepos(t)
	ctx := context.Background()
	if err := os.WriteFile(filepath.Join(upstream, "a.txt"), []byte("author\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runUserGit(ctx, upstream, "add", "-A"); err != nil {
		t.Fatal(err)
	}
	if _, err := runUserGit(ctx, upstream, "commit", "-m", "author: change a"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(local, "a.txt"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runUserGit(ctx, local, "add", "-A"); err != nil {
		t.Fatal(err)
	}
	if _, err := runUserGit(ctx, local, "commit", "-m", "mine: change a"); err != nil {
		t.Fatal(err)
	}
	err := upstreamMerge(ctx, local, upstream)
	if err == nil || !strings.Contains(err.Error(), "冲突") || !strings.Contains(err.Error(), "a.txt") {
		t.Fatalf("merge error = %v, want a conflict naming a.txt", err)
	}
	if out, _ := runUserGit(ctx, local, "status", "--porcelain"); strings.TrimSpace(out) != "" {
		t.Fatalf("merge was not aborted: %q", out)
	}
	if b, _ := os.ReadFile(filepath.Join(local, "a.txt")); strings.TrimSpace(string(b)) != "mine" {
		t.Fatalf("local a.txt = %q after aborted merge", b)
	}
	refs, _ := runUserGit(ctx, local, "for-each-ref", "--format=%(refname:short)", "refs/heads/backup/")
	if !strings.Contains(refs, "backup/pre-sync-") {
		t.Fatalf("backup branch missing: %q", refs)
	}
}

func TestUpstreamSyncSettingsCheck(t *testing.T) {
	upstream, local := upstreamTestRepos(t)
	ctx := context.Background()
	if err := os.WriteFile(filepath.Join(upstream, "b.txt"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runUserGit(ctx, upstream, "add", "-A"); err != nil {
		t.Fatal(err)
	}
	if _, err := runUserGit(ctx, upstream, "commit", "-m", "author: add b"); err != nil {
		t.Fatal(err)
	}
	a := withRoots(&app{pages: []*page{stub("推荐", 1)}, settingsOpen: true, settingsWasOpen: true, settingsPage: settingsAbout, posted: make(chan func(), 16)})
	a.upstream.sourceDir = local
	a.upstream.repo = upstream
	tt := newTester(a)
	tt.Frame()
	if !tt.HasText("同步作者更新") || !tt.HasText("自动检查作者更新") {
		t.Fatalf("sync settings missing: %q", tt.Texts())
	}
	tvClickScrolled(t, a, tt, tl("检查更新"))
	deadline := time.After(30 * time.Second)
	for !(a.upstream.checked && !a.upstream.checking) {
		select {
		case fn := <-a.posted:
			fn()
			tt.Frame()
		case <-time.After(5 * time.Millisecond):
		case <-deadline:
			t.Fatalf("timed out waiting for upstream check; err %q texts=%q", a.upstream.err, tt.Texts())
		}
	}
	if a.upstream.behind != 1 {
		t.Fatalf("behind = %d (err %q)", a.upstream.behind, a.upstream.err)
	}
}

func TestSwapRunningExecutableReplacesTarget(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "app"+exeSuffixForTest())
	staged := exe + ".new" + exeSuffixForTest()
	if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(staged, []byte("new"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := swapRunningExecutable(exe, staged); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(exe); err != nil || string(b) != "new" {
		t.Fatalf("exe after swap = %q (%v)", b, err)
	}
	if _, err := os.Stat(staged); !os.IsNotExist(err) {
		t.Fatalf("staged executable still present: %v", err)
	}
}

func exeSuffixForTest() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}
