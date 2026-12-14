package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// upstreamSyncState is 同步作者更新: checking margbug01/MyDouyin's main branch,
// merging it into the local checkout while keeping our commits, and rebuilding.
type upstreamSyncState struct {
	// configuration, from settings
	auto      bool   // check on launch and every 6 hours
	repo      string // upstream repo URL; "" for github.com/margbug01/MyDouyin
	sourceDir string // local checkout; "" resolved from the executable
	goPath    string // go toolchain; "" resolved from PATH or .tools

	// status, main thread
	checking  bool
	syncing   bool
	behind    int
	subject   string
	checked   bool
	checkedAt time.Time
	err       string
}

// watchUpstreamSync checks the author's repo when the app starts and every
// six hours, when 自动检查作者更新 is on.
func (a *app) watchUpstreamSync() {
	go func() {
		time.Sleep(3 * time.Second)
		for {
			a.post(func() {
				if a.upstream.auto && !a.upstream.syncing && !a.upstream.checking {
					a.checkUpstream(false)
				}
			})
			time.Sleep(updateEvery)
		}
	}()
}

// upstreamRepoURL is the configured upstream repository, or the author's.
func (a *app) upstreamRepoURL() string {
	repo := strings.TrimSpace(a.upstream.repo)
	if repo == "" {
		return "https://github.com/margbug01/MyDouyin"
	}
	if strings.Contains(repo, "://") || strings.HasPrefix(repo, "git@") || filepath.IsAbs(repo) || strings.HasPrefix(repo, ".") {
		return repo
	}
	repo = strings.TrimPrefix(strings.TrimSuffix(repo, "/"), "/")
	repo = strings.TrimPrefix(repo, "github.com/")
	return "https://github.com/" + repo
}

// upstreamRoot finds the local checkout: the configured source folder, or the
// one above the executable (the build folder sits inside it).
func (a *app) upstreamRoot() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	root := strings.TrimSpace(a.upstream.sourceDir)
	if root == "" {
		root = findUpstreamSourceDir(filepath.Dir(exe))
	}
	if root == "" {
		return "", errors.New("没找到本地源码目录，请在设置里填写")
	}
	return filepath.Clean(root), nil
}

// upstreamGo finds the go toolchain: the configured path, on PATH, or the
// portable one under .tools beside the checkout.
func (a *app) upstreamGo(root string) (string, error) {
	if p := strings.TrimSpace(a.upstream.goPath); p != "" {
		return p, nil
	}
	if p := findUpstreamGo(root); p != "" {
		return p, nil
	}
	return "", errors.New("没找到 Go 工具链，请在设置里填写 go 的路径")
}

// findUpstreamSourceDir looks up from dir for the checkout: a go.mod that
// names module douyin.
func findUpstreamSourceDir(dir string) string {
	for i := 0; i < 8; i++ {
		if b, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil && strings.Contains(string(b), "module douyin") {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

// findUpstreamGo finds go on PATH, or the portable toolchain this fork keeps
// under .tools beside the checkout.
func findUpstreamGo(root string) string {
	name := "go"
	if runtime.GOOS == "windows" {
		name = "go.exe"
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	for i, base := 0, root; i < 3; i++ {
		p := filepath.Join(base, ".tools", "go", "bin", name)
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
		parent := filepath.Dir(base)
		if parent == base {
			break
		}
		base = parent
	}
	return ""
}

// checkUpstream asks whether the author's main branch has commits the local
// checkout does not.
func (a *app) checkUpstream(manual bool) {
	u := &a.upstream
	if u.checking || u.syncing {
		return
	}
	root, err := a.upstreamRoot()
	if err != nil {
		if manual {
			u.err = "检查失败：" + err.Error()
		}
		return
	}
	repo := a.upstreamRepoURL()
	u.checking = true
	if manual {
		u.err = ""
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		behind, subject, err := upstreamBehind(ctx, root, repo)
		a.post(func() {
			u.checking = false
			u.checked, u.checkedAt = true, time.Now()
			if err != nil {
				if manual {
					u.err = "检查失败：" + err.Error()
				}
				return
			}
			u.behind, u.subject, u.err = behind, subject, ""
		})
	}()
}

// upstreamBehind fetches the author's main and counts the commits the local
// HEAD lacks, with the newest one's short hash and subject.
func upstreamBehind(ctx context.Context, root, repo string) (int, string, error) {
	if _, err := runUserGit(ctx, root, "fetch", "--quiet", repo, "main"); err != nil {
		return 0, "", err
	}
	out, err := runUserGit(ctx, root, "rev-list", "--count", "HEAD..FETCH_HEAD")
	if err != nil {
		return 0, "", err
	}
	behind, _ := strconv.Atoi(strings.TrimSpace(out))
	subject, _ := runUserGit(ctx, root, "log", "-1", "--format=%h %s", "FETCH_HEAD")
	return behind, strings.TrimSpace(subject), nil
}

// syncUpstream merges the author's main into the local checkout (keeping our
// commits on top), rebuilds the executable, and restarts into it. A conflict
// stops the merge and is reported; it never resolves itself.
func (a *app) syncUpstream() {
	u := &a.upstream
	if u.checking || u.syncing {
		return
	}
	root, err := a.upstreamRoot()
	if err != nil {
		u.err = "同步失败：" + err.Error()
		return
	}
	goExe, err := a.upstreamGo(root)
	if err != nil {
		u.err = "同步失败：" + err.Error()
		return
	}
	repo := a.upstreamRepoURL()
	exe, err := os.Executable()
	if err != nil {
		u.err = "同步失败：" + err.Error()
		return
	}
	u.syncing, u.err = true, ""
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		staged, err := upstreamMergeAndBuild(ctx, root, repo, goExe, exe)
		if err == nil {
			err = swapRunningExecutable(exe, staged)
		}
		a.post(func() {
			u.syncing = false
			u.checked, u.checkedAt = true, time.Now()
			if err != nil {
				u.err = "同步失败：" + err.Error()
				return
			}
			u.behind, u.subject, u.err = 0, "", ""
			a.toast = "已同步作者更新并重新编译，正在重启…"
			a.relaunchUpdated()
		})
	}()
}

// upstreamMergeAndBuild merges the author's main into the checkout, then
// builds exe into a staged path beside it; it returns staged.
func upstreamMergeAndBuild(ctx context.Context, root, repo, goExe, exe string) (string, error) {
	if err := upstreamMerge(ctx, root, repo); err != nil {
		return "", err
	}
	staged := exe + ".new"
	if runtime.GOOS == "windows" {
		staged += ".exe"
	}
	if err := goBuildUpstream(ctx, root, goExe, staged); err != nil {
		return "", err
	}
	return staged, nil
}

// upstreamMerge merges FETCH_HEAD into the checkout after a clean-tree check
// and a backup branch. On a conflict it aborts the merge and names the files.
func upstreamMerge(ctx context.Context, root, repo string) error {
	out, err := runUserGit(ctx, root, "status", "--porcelain")
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) != "" {
		return errors.New("源码目录还有未提交的改动，请先提交或暂存后再同步")
	}
	backup := "backup/pre-sync-" + time.Now().Format("20060102-150405")
	if _, err := runUserGit(ctx, root, "branch", backup); err != nil {
		return errors.New("创建备份分支失败：" + err.Error())
	}
	if _, err := runUserGit(ctx, root, "fetch", "--quiet", repo, "main"); err != nil {
		return errors.New("拉取作者更新失败：" + err.Error())
	}
	if _, err := runUserGit(ctx, root, "merge", "--no-edit", "FETCH_HEAD"); err != nil {
		conflicts, _ := runUserGit(ctx, root, "diff", "--name-only", "--diff-filter=U")
		_, _ = runUserGit(ctx, root, "merge", "--abort")
		if c := strings.TrimSpace(conflicts); c != "" {
			return fmt.Errorf("与你的改动有冲突：%s（已中止合并，备份分支 %s）", strings.ReplaceAll(c, "\n", "、"), backup)
		}
		return errors.New("合并失败：" + err.Error())
	}
	return nil
}

// goBuildUpstream runs go build in root, writing its output to out and keeping
// the tail of the output for a failure.
func goBuildUpstream(ctx context.Context, root, goExe, out string) error {
	_ = os.Remove(out)
	ensureWinRes(root)
	args := []string{"build", "-o", out}
	if runtime.GOOS == "windows" {
		// Without the GUI subsystem the rebuilt app opens a console window.
		args = append(args, "-ldflags", "-H=windowsgui")
	}
	args = append(args, ".")
	cmd := exec.CommandContext(ctx, goExe, args...)
	hideExecWindow(cmd)
	cmd.Dir = root
	cmd.Env = upstreamGoEnv(root)
	combined, err := cmd.CombinedOutput()
	if err != nil {
		tail := strings.TrimSpace(string(combined))
		if len(tail) > 1500 {
			tail = tail[len(tail)-1500:]
		}
		if tail == "" {
			return errors.New("重新编译失败：" + err.Error())
		}
		return errors.New("重新编译失败：" + tail)
	}
	return nil
}

// ensureWinRes links the app's icon resource into the rebuilt executable: a
// plain go build embeds none, and the pinned taskbar shortcut would be blank.
// Best effort: without the asset the build still works.
func ensureWinRes(root string) {
	if runtime.GOOS != "windows" {
		return
	}
	name := "rsrc_windows_" + runtime.GOARCH + ".syso"
	data, err := os.ReadFile(filepath.Join(root, "scripts", "winres", name))
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(root, name), data, 0o644)
}

// upstreamGoEnv is the environment for go build: the portable toolchain's
// cache dirs this fork keeps under .tools, and the repo's git proxy when the
// environment has none (module downloads when go.mod changed).
func upstreamGoEnv(root string) []string {
	env := os.Environ()
	has := func(key string) bool {
		for _, kv := range env {
			if strings.HasPrefix(kv, key+"=") && len(kv) > len(key)+1 {
				return true
			}
		}
		return false
	}
	set := func(key, value string) {
		if !has(key) {
			env = append(env, key+"="+value)
		}
	}
	base := root
	for i := 0; i < 2; i++ {
		if tools := filepath.Join(base, ".tools"); isDir(tools) {
			set("GOCACHE", filepath.Join(tools, "gocache"))
			set("GOMODCACHE", filepath.Join(tools, "gomodcache"))
			set("GOPATH", filepath.Join(tools, "gopath"))
			set("GOTMPDIR", filepath.Join(tools, "gotmp"))
		}
		parent := filepath.Dir(base)
		if parent == base {
			break
		}
		base = parent
	}
	if !has("HTTPS_PROXY") && !has("https_proxy") {
		if p, err := runUserGit(context.Background(), root, "config", "--get", "http.proxy"); err == nil {
			if proxy := strings.TrimSpace(p); proxy != "" {
				env = append(env, "HTTPS_PROXY="+proxy, "HTTP_PROXY="+proxy)
			}
		}
	}
	return env
}

// swapRunningExecutable puts the rebuilt executable at exe's path so mygo's
// Relaunch starts it. Windows allows renaming the running executable aside.
func swapRunningExecutable(exe, staged string) error {
	if runtime.GOOS == "windows" {
		aside := exe + ".old-" + strconv.Itoa(os.Getpid())
		if err := os.Rename(exe, aside); err != nil {
			return errors.New("替换程序失败：" + err.Error())
		}
		if err := os.Rename(staged, exe); err != nil {
			_ = os.Rename(aside, exe)
			return errors.New("替换程序失败：" + err.Error())
		}
		return nil
	}
	if err := os.Rename(staged, exe); err != nil {
		return errors.New("替换程序失败：" + err.Error())
	}
	return nil
}

// cleanUpstreamLeftovers removes the executables moved aside by earlier
// syncs, once the app that ran them has gone.
func cleanUpstreamLeftovers() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	olds, _ := filepath.Glob(exe + ".old-*")
	for _, p := range olds {
		_ = os.Remove(p)
	}
}

// runUserGit runs git in dir, returning its combined output.
func runUserGit(ctx context.Context, dir string, args ...string) (string, error) {
	git, err := exec.LookPath("git")
	if err != nil {
		return "", err
	}
	full := append([]string{"-C", dir}, args...)
	cmd := exec.CommandContext(ctx, git, full...)
	hideExecWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return string(out), err
		}
		return string(out), errors.New(msg)
	}
	return string(out), nil
}

// upstreamSyncRows renders 同步作者更新 in 备份与关于.
func (a *app) upstreamSyncRows(c *ui.Context, row func(string, string, func()), disclosure func(string, string, string, string, bool, *bool, func())) {
	u := &a.upstream
	status := "未检查"
	switch {
	case u.checking:
		status = "正在检查…"
	case u.syncing:
		status = "正在同步并重新编译…"
	case u.err != "":
		status = u.err
	case u.behind > 0:
		status = fmt.Sprintf("发现作者更新 %d 个提交：%s", u.behind, u.subject)
	case u.checked:
		status = "已是最新版本"
	}
	row("同步作者更新", status, func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			check := ui.Button(c.Key("upstream-check"), tl("检查更新"))
			if u.checking || u.syncing {
				check.Disabled(true)
			} else if check.Clicked() {
				a.checkUpstream(true)
			}
			sync := ui.Button(c.Key("upstream-sync"), tl("同步并重新编译"))
			if u.checking || u.syncing {
				sync.Disabled(true)
			} else if sync.Clicked() {
				a.syncUpstream()
			}
		})
	})
	row("自动检查作者更新", "启动时及每 6 小时检查作者的仓库有没有新提交", func() {
		ui.Switch(c.Key("upstreamAuto"), &a.upstream.auto).Label(tl("自动检查作者更新"))
	})
	disclosure("upstream-paths", "同步设置（源码目录 / Go 工具链 / 上游仓库）", "源码目录留空时从程序所在目录向上查找，Go 留空时自动查找", "", false, &a.settingsUpstreamOpen, func() {
		row("上游仓库", "作者的仓库地址，留空默认 margbug01/MyDouyin", func() {
			ui.TextInput(c.Key("upstreamRepo"), &a.upstream.repo).Width(300).Height(28).
				Placeholder(tl("margbug01/MyDouyin")).Label(tl("上游仓库"))
		})
		row("源码目录", "本地源码目录，留空从程序所在目录向上查找", func() {
			ui.TextInput(c.Key("upstreamDir"), &a.upstream.sourceDir).Width(300).Height(28).
				Placeholder(tl("自动查找")).Label(tl("源码目录"))
		})
		row("Go 工具链", "go 可执行文件路径，留空自动查找", func() {
			ui.TextInput(c.Key("upstreamGo"), &a.upstream.goPath).Width(300).Height(28).
				Placeholder(tl("自动查找")).Label(tl("Go 工具链"))
		})
	})
}

// showUpstreamPill is whether the title bar shows that the author has
// commits to pull.
func (a *app) showUpstreamPill() bool {
	u := &a.upstream
	return u.behind > 0 && !u.syncing
}

// upstreamPill sits beside the update pill when the author's main has commits
// the local checkout lacks; a click opens 备份与关于.
func (a *app) upstreamPill(c *ui.Context) {
	if !a.showUpstreamPill() {
		return
	}
	u := &a.upstream
	b := ui.ButtonBase(c.Key("upstream-pill")).Height(32).Padding(0, 11, 0, 9).Gap(6).Radius(16).
		AlignItems(ui.Center).FocusRing(false).Label(tl(fmt.Sprintf("发现作者更新 %d 个提交", u.behind)))
	bg := onOff(b.Hovered(), pal.pillHoverBg, pal.pillBg)
	bd := pal.accent.Alpha(onOff(b.Hovered(), float32(0.75), float32(0.45)))
	b.Background(bg).Border(1, bd).Children(func() {
		ui.Box(c).Size(7, 7).Radius(4).Background(pal.accent)
		ui.Text(c, tl(fmt.Sprintf("作者更新 %d", u.behind))).FontSize(12).FontWeight(600).TextColor(pal.strong).SingleLine()
	})
	if b.Clicked() {
		a.openSettings(settingsAbout)
	}
}
