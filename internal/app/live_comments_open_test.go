package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"douyin/internal/dy"

	"github.com/egoist/mygo"
)

// A live room met in a feed starts with its interaction panel closed unless
// 直播自动展开互动 is on; the bar's 互动 chip opens it.
func TestLiveRoomChatStartsClosedUnlessEnabled(t *testing.T) {
	t.Parallel()
	live := func() *dy.Live { return &dy.Live{RoomID: "123456", WebRID: "654321", Viewers: "18"} }

	p := stub("推荐", 1)
	p.list[0].v.Live = live()
	a := withRoots(&app{pages: []*page{p}, win: &mygo.Window{}, signedIn: true})
	a.syncLiveRoom(p)
	if a.liveChat == nil || !a.liveChat.hidden {
		t.Fatalf("live chat should start closed by default (chat=%v hidden=%v)", a.liveChat != nil, a.liveChat != nil && a.liveChat.hidden)
	}
	a.win = nil // render headless
	tt := newTester(a)
	tt.Frame()
	tt.Frame()
	if tt.HasText("直播互动") {
		t.Fatalf("closed live chat panel still shown: %q", tt.Texts())
	}
	if err := tt.Click("互动"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("直播互动") {
		t.Fatalf("互动 did not open the live chat panel: %q", tt.Texts())
	}
	a.closeLiveRoom()

	q := stub("推荐", 1)
	q.list[0].v.Live = live()
	b := withRoots(&app{pages: []*page{q}, win: &mygo.Window{}, signedIn: true, liveCommentsOpen: true})
	b.syncLiveRoom(q)
	if b.liveChat == nil || b.liveChat.hidden {
		t.Fatal("with 直播自动展开互动 on, a live room's chat panel should start open")
	}
	b.closeLiveRoom()
}

// The 直播自动展开互动 switch in 设置 → 各模式专属 → 抖音 persists to
// settings.json and reloads on the next launch.
func TestLiveCommentsOpenSettingPersists(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := filepath.Join(dir, "settings.json")

	legacyFile := filepath.Join(dir, "legacy.json")
	if err := os.WriteFile(legacyFile, []byte(`{"autoNext":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	legacy := &app{}
	legacy.loadSettings(legacyFile)
	if legacy.liveCommentsOpen {
		t.Fatal("legacy settings without liveCommentsOpen should default to false")
	}

	a := withRoots(&app{pages: []*page{stub("推荐", 1)}})
	a.loadSettings(file)
	if a.liveCommentsOpen {
		t.Fatal("default liveCommentsOpen should be false")
	}
	tt := newTester(a)
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("%v", err)
	}
	tt.Frame()
	clickScrolled(t, tt, "直播自动展开互动开关")
	tt.Frame()
	if !a.liveCommentsOpen {
		t.Fatalf("clicking 直播自动展开互动开关 did not enable it: %q", tt.Texts())
	}
	flushTestSettings(t, a)
	b, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(b), `"liveCommentsOpen": true`) {
		t.Fatalf("settings.json missing liveCommentsOpen=true: %s, err=%v", b, err)
	}
	reloaded := &app{}
	reloaded.loadSettings(file)
	if !reloaded.liveCommentsOpen || !reloaded.current().LiveCommentsOpen {
		t.Fatalf("reloaded liveCommentsOpen = %v, want true", reloaded.liveCommentsOpen)
	}
}
