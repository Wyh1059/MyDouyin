package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"douyin/internal/dy"
)

// 强制最高画质 makes each Douyin video play its finest gear; a video without
// the top gear falls back to the best it has below it, and turning the switch
// off returns to the chosen definition.
func TestForceTopQualityPlaysFinestGear(t *testing.T) {
	t.Parallel()
	v4k := dy.Video{
		PlayURL: "https://x/540",
		Qualities: []dy.Quality{
			{Name: "4K", URL: "https://x/4k"},
			{Name: "2K", URL: "https://x/2k"},
			{Name: "1080P", URL: "https://x/1080"},
			{Name: "540P", URL: "https://x/540"},
		},
	}
	v1080 := dy.Video{
		PlayURL: "https://x/540",
		Qualities: []dy.Quality{
			{Name: "1080P", URL: "https://x/1080"},
			{Name: "720P", URL: "https://x/720"},
		},
	}
	a := &app{quality: "2K"}
	if got := videoQuality(v4k, a.effectiveQuality()).URL; got != "https://x/2k" {
		t.Fatalf("with 2K chosen a 4K video plays %s, want 2K", got)
	}
	a.forceTopQuality = true
	if got := a.effectiveQuality(); got != "4K" {
		t.Fatalf("effectiveQuality = %q, want 4K (the top gear)", got)
	}
	if got := videoQuality(v4k, a.effectiveQuality()).URL; got != "https://x/4k" {
		t.Fatalf("forced: 4K video plays %s, want 4K", got)
	}
	if got := videoQuality(v1080, a.effectiveQuality()).URL; got != "https://x/1080" {
		t.Fatalf("forced: 1080P video plays %s, want its highest gear 1080P", got)
	}
	a.forceTopQuality = false
	if got := videoQuality(v1080, a.effectiveQuality()).URL; got != "https://x/1080" {
		t.Fatalf("unforced: 1080P video with 2K chosen plays %s, want the best below 2K", got)
	}
}

// The bar's quality menu offers 最高画质: choosing it forces the finest gear
// and the chip then shows what the video really plays; choosing another
// definition turns forcing off and keeps that choice.
func TestForceTopQualityBarMenu(t *testing.T) {
	t.Parallel()
	p := stub("推荐", 2)
	p.list[0].v.Qualities = []dy.Quality{
		{Name: "4K", URL: "https://x/4k"},
		{Name: "1080P", URL: "https://x/1080"},
	}
	ready(t, p.list[0])
	a := withRoots(&app{pages: []*page{p}, posted: make(chan func(), 16)})
	tt := newTester(a)
	tt.Frame()
	tt.Frame() // the bar learns the widths of its groups in its first frame
	if err := tt.Click("清晰度：智能"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("最高画质") {
		t.Fatalf("quality menu has no 最高画质: %q", tt.Texts())
	}
	if err := tt.Click("最高画质"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Frame()
	if !a.forceTopQuality {
		t.Fatalf("clicking 最高画质 did not enable 强制最高画质: %q", tt.Texts())
	}
	ready(t, p.list[0])
	a.fill()
	tt.Frame()
	if !tt.HasText("清晰度：4K") {
		t.Fatalf("the bar does not show the finest gear: %q", tt.Texts())
	}
	if err := tt.Click("清晰度：4K"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("1080P"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Frame()
	if a.forceTopQuality || a.quality != "1080P" {
		t.Fatalf("choosing 1080P left force=%v quality=%q", a.forceTopQuality, a.quality)
	}
}

// The 强制最高画质 switch in 设置 → 各模式专属 → 抖音 persists to settings.json
// and reloads on the next launch.
func TestForceTopQualitySettingPersists(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := filepath.Join(dir, "settings.json")

	legacyFile := filepath.Join(dir, "legacy.json")
	if err := os.WriteFile(legacyFile, []byte(`{"autoNext":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	legacy := &app{}
	legacy.loadSettings(legacyFile)
	if legacy.forceTopQuality {
		t.Fatal("legacy settings without forceTopQuality should default to false")
	}

	a := withRoots(&app{pages: []*page{stub("推荐", 1)}})
	a.loadSettings(file)
	if a.forceTopQuality {
		t.Fatal("default forceTopQuality should be false")
	}
	tt := newTester(a)
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("%v", err)
	}
	tt.Frame()
	clickScrolled(t, tt, "强制最高画质开关")
	tt.Frame()
	if !a.forceTopQuality {
		t.Fatalf("clicking 强制最高画质开关 did not enable it: %q", tt.Texts())
	}
	flushTestSettings(t, a)
	b, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(b), `"forceTopQuality": true`) {
		t.Fatalf("settings.json missing forceTopQuality=true: %s, err=%v", b, err)
	}
	reloaded := &app{}
	reloaded.loadSettings(file)
	if !reloaded.forceTopQuality || !reloaded.current().ForceTopQuality {
		t.Fatalf("reloaded forceTopQuality = %v, want true", reloaded.forceTopQuality)
	}
}
