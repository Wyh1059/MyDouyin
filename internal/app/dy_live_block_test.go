package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"douyin/internal/dy"
	"github.com/egoist/mygo/ui"
)

func dyLiveBlockVideo(id, author, desc string) dy.Video {
	return dyRuleVideo(id, func(v *dy.Video) {
		v.Author, v.Desc = author, desc
		v.AuthorID = "sec-" + id
		v.Live = &dy.Live{WebRID: "web-" + id, RoomID: id, Viewers: "19"}
	})
}

// 屏蔽关键词（全站） is not the 推荐-only rule: a keyword matched in a live
// room's streamer or title, or in a work's creator or caption, leaves every
// Douyin list: 推荐, 直播 tab, an author's works, search, 喜欢 and 精选.
func TestDyHiddenKeywordAppliesToEveryList(t *testing.T) {
	t.Parallel()
	a := withRoots(&app{pages: []*page{stub("推荐", 1)}})
	a.dyf.rules = dyFilter{HiddenKeywords: []string{"烦人主播"}}
	live := dyLiveBlockVideo("live", "烦人主播", "今晚直播")
	work := dyRuleVideo("work", func(v *dy.Video) { v.Author, v.Desc = "烦人主播", "他的推荐视频" })
	word := dyRuleVideo("word", func(v *dy.Video) { v.Author, v.Desc = "别的主播", "标题里有 烦人主播 四个字" })
	fine := dyRuleVideo("fine", func(v *dy.Video) { v.Author, v.Desc = "好主播", "正常视频" })
	liveTab := &page{title: "直播", liveOnly: true, grid: true}
	author := &page{title: "作者", authorID: "u1"}
	liked := &page{title: "喜欢"}
	search := &page{title: "搜索"}
	picks := &page{title: "精选"}
	for _, p := range []*page{a.feed, liveTab, author, liked, search, picks} {
		for _, v := range []dy.Video{live, work, word} {
			if skip, why := a.shouldFilterDouyinVideo(p, v); !skip || why != dySkipHidden {
				t.Errorf("%s %s: skip %v (%s), want hidden", p.title, v.ID, skip, why)
			}
		}
		if skip, _ := a.shouldFilterDouyinVideo(p, fine); skip {
			t.Errorf("%s: unrelated work skipped", p.title)
		}
		if !a.filters(p) {
			t.Errorf("%s: filters false, so loaded lists would keep hidden items", p.title)
		}
	}
	// Case-insensitive, trimmed; a blank keyword matches nothing.
	a.dyf.rules = dyFilter{HiddenKeywords: []string{"  GAME  ", " "}}
	if skip, _ := a.shouldFilterDouyinVideo(a.feed, dyRuleVideo("g", func(v *dy.Video) { v.Desc = "new game out" })); !skip {
		t.Error("case-insensitive keyword did not match")
	}
	if skip, _ := a.shouldFilterDouyinVideo(a.feed, dyRuleVideo("s", nil)); skip {
		t.Error("blank keyword skipped a work")
	}
}

// A right click on the live room playing in 推荐 hides it by its streamer's
// name as a keyword at once: the live, the streamer's recommended videos
// already in the list, and later items carrying the keyword all go; 设置
// lists the keyword and removes it again.
func TestDyLiveRightClickBlocksKeywordEverywhere(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "settings.json")
	feed := stub("推荐", 5)
	feed.list[0].v = dyLiveBlockVideo("live:1", "烦人主播", "深夜聊天")
	feed.list[0].loading = false
	feed.list[1].v = dyRuleVideo("work:1", func(v *dy.Video) {
		v.Author, v.AuthorID, v.Desc = "烦人主播", "sec-bad", "他的推荐视频"
	})
	feed.list[2].v = dyRuleVideo("word", func(v *dy.Video) {
		v.Author, v.Desc = "别的主播", "这个视频标题提到 烦人主播"
	})
	feed.list[3].v = dyLiveBlockVideo("live:2", "好主播", "别人的直播")
	feed.list[3].loading = false
	feed.list[4].v = dyRuleVideo("next", func(v *dy.Video) { v.Author, v.Desc = "别的主播", "别的视频" })
	for _, s := range feed.list[1:] {
		if s.v.Live == nil {
			ready(t, s)
		}
	}
	a := withRoots(&app{pages: []*page{feed}})
	a.loadSettings(file)
	tt := newTester(a)
	tt.Frame()
	tt.RightClickAt(500, 300)
	tt.Frame()
	menu := tt.Menu()
	if !slices.Contains(menu, "屏蔽此直播（关键词：烦人主播）") || !slices.Contains(menu, "添加屏蔽关键词…") {
		t.Fatalf("live picture menu: %q", menu)
	}
	if err := tt.ChooseMenuItem("屏蔽此直播（关键词：烦人主播）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.dyf.rules.HiddenKeywords; len(got) != 1 || got[0] != "烦人主播" {
		t.Fatalf("hidden keywords: %q", got)
	}
	if len(feed.list) != 2 || feed.list[0].v.ID != "live:2" || feed.list[1].v.ID != "next" {
		t.Fatalf("feed after blocking: %+v", feed.list)
	}
	if !tt.HasText("已屏蔽关键词：烦人主播") {
		t.Fatalf("no toast: %q", tt.Texts())
	}

	// 设置 → 抖音 → 推荐流过滤与屏蔽 shows the 全站 keyword and removes it.
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	a.settingsQuery = "推荐流过滤与屏蔽"
	tt.Frame()
	if err := tt.Click("推荐流过滤与屏蔽"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("屏蔽关键词（全站）") || !tt.HasText("移除 烦人主播") {
		t.Fatalf("settings: %q", tt.Texts())
	}
	if err := tt.Click("移除 烦人主播"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Frame()
	if len(a.dyf.rules.HiddenKeywords) != 0 {
		t.Fatalf("still hidden: %q", a.dyf.rules.HiddenKeywords)
	}

	// Kept in settings.json for the next launch.
	a.dyHideKeyword("烦人主播")
	flushTestSettings(t, a)
	if b, err := os.ReadFile(file); err != nil || !strings.Contains(string(b), `"hiddenKeywords": [`) || !strings.Contains(string(b), `"烦人主播"`) {
		t.Fatalf("settings.json: %s, %v", b, err)
	}
	again := &app{}
	again.loadSettings(file)
	if got := again.dyf.rules.HiddenKeywords; len(got) != 1 || got[0] != "烦人主播" {
		t.Fatalf("reloaded hidden keywords: %q", got)
	}
}

// 添加屏蔽关键词… opens a dialog filled with the streamer's name to edit;
// the keyword typed there hides works and live rooms carrying it (by title or
// creator) on every list, and a cancelled dialog adds nothing.
func TestDyLiveKeywordDialogAddsTypedKeyword(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "settings.json")
	feed := stub("推荐", 4)
	feed.list[0].v = dyLiveBlockVideo("live:1", "烦人主播", "深夜聊天")
	feed.list[0].loading = false
	feed.list[1].v = dyRuleVideo("title", func(v *dy.Video) { v.Author, v.Desc = "别的主播", "标题带 深夜聊天 的视频" })
	feed.list[2].v = dyRuleVideo("work", func(v *dy.Video) { v.Author, v.Desc = "烦人主播", "他的推荐视频" })
	feed.list[3].v = dyRuleVideo("next", func(v *dy.Video) { v.Author, v.Desc = "别的主播", "正常视频" })
	for _, s := range feed.list[1:] {
		ready(t, s)
	}
	a := withRoots(&app{pages: []*page{feed}})
	a.loadSettings(file)
	tt := newTester(a)
	tt.Frame()
	tt.RightClickAt(500, 300)
	tt.Frame()
	if err := tt.ChooseMenuItem("添加屏蔽关键词…"); err != nil {
		t.Fatalf("%v: %q", err, tt.Menu())
	}
	tt.Frame()
	tt.Frame()
	if !a.dyf.keywordOpen || a.dyf.keywordDraft != "烦人主播" || !tt.HasText("添加屏蔽关键词") {
		t.Fatalf("dialog: open %v draft %q texts %q", a.dyf.keywordOpen, a.dyf.keywordDraft, tt.Texts())
	}
	// 取消 adds nothing.
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Frame()
	if a.dyf.keywordOpen || len(a.dyf.rules.HiddenKeywords) != 0 || len(feed.list) != 4 {
		t.Fatalf("cancel: open %v hidden %q list %d", a.dyf.keywordOpen, a.dyf.rules.HiddenKeywords, len(feed.list))
	}

	tt.RightClickAt(500, 300)
	tt.Frame()
	if err := tt.ChooseMenuItem("添加屏蔽关键词…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	// Replace the prefilled streamer name with a keyword of the title.
	for range len([]rune("烦人主播")) {
		tt.Key(0, ui.KeyBackspace)
	}
	tt.Type("深夜")
	tt.Frame()
	if a.dyf.keywordDraft != "深夜" {
		t.Fatalf("typed draft: %q", a.dyf.keywordDraft)
	}
	if err := tt.Click("添加屏蔽"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Frame()
	if a.dyf.keywordOpen || len(a.dyf.rules.HiddenKeywords) != 1 || a.dyf.rules.HiddenKeywords[0] != "深夜" {
		t.Fatalf("confirm: open %v hidden %q", a.dyf.keywordOpen, a.dyf.rules.HiddenKeywords)
	}
	// The live room and the title-matched work leave; the streamer's other
	// work (no 深夜 in its creator or caption) and the unrelated one stay.
	if len(feed.list) != 2 || feed.list[0].v.ID != "work" || feed.list[1].v.ID != "next" {
		t.Fatalf("feed after title keyword: %+v", feed.list)
	}
	if !tt.HasText("已屏蔽关键词：深夜") {
		t.Fatalf("no toast: %q", tt.Texts())
	}
}

// A live room's card in a grid (直播 tab and the like) offers the same right
// click: blocking there removes the live and the streamer's works from the
// list, and other creators stay.
func TestDyLiveCardRightClickBlocksKeyword(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "settings.json")
	liveTab := stub("直播", 3)
	liveTab.grid, liveTab.liveOnly = true, true
	liveTab.list[0].v = dyLiveBlockVideo("live:1", "烦人主播", "深夜聊天")
	liveTab.list[1].v = dyLiveBlockVideo("live:2", "好主播", "别人的直播")
	liveTab.list[1].v.AuthorID = "sec-good"
	liveTab.list[2].v = dyRuleVideo("work", func(v *dy.Video) { v.Author, v.Desc = "烦人主播", "他的推荐视频" })
	for _, s := range liveTab.list {
		s.loading = false
	}
	a := withRoots(&app{pages: []*page{liveTab}})
	a.loadSettings(file)
	tt := newTester(a)
	tt.Frame()
	r, ok := tt.Find("深夜聊天")
	if !ok {
		t.Fatalf("no live card: %q", tt.Texts())
	}
	tt.RightClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if menu := tt.Menu(); !slices.Contains(menu, "屏蔽此直播（关键词：烦人主播）") {
		t.Fatalf("live card menu: %q", menu)
	}
	if err := tt.ChooseMenuItem("屏蔽此直播（关键词：烦人主播）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(liveTab.list) != 1 || liveTab.list[0].v.ID != "live:2" {
		t.Fatalf("直播 list after blocking: %+v", liveTab.list)
	}
}
