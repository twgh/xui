package ui

import (
	"testing"

	"github.com/twgh/xui"
)

// TestIndicatorEvaluate 覆盖计数 / 0 / showZero / 封顶 / 文本 / 小红点 / 状态点 / 颜色的优先级。
func TestIndicatorEvaluate(t *testing.T) {
	cases := []struct {
		name string
		b    Indicator
		mode indicatorMode
		text string
	}{
		{"空徽标隐藏", Indicator{overflowCount: 99}, indicatorHidden, ""},
		{"计数 5", Indicator{count: 5, countSet: true, overflowCount: 99}, indicatorCount, "5"},
		{"计数 0 默认隐藏", Indicator{count: 0, countSet: true, overflowCount: 99}, indicatorHidden, ""},
		{"计数 0 + showZero", Indicator{count: 0, countSet: true, showZero: true, overflowCount: 99}, indicatorCount, "0"},
		{"封顶默认 99", Indicator{count: 100, countSet: true, overflowCount: 99}, indicatorCount, "99+"},
		{"封顶恰好等于不封", Indicator{count: 99, countSet: true, overflowCount: 99}, indicatorCount, "99"},
		{"自定义封顶", Indicator{count: 1000, countSet: true, overflowCount: 999}, indicatorCount, "999+"},
		{"负计数照常显示", Indicator{count: -1, countSet: true, overflowCount: 99}, indicatorCount, "-1"},
		{"文本计数不参与封顶", Indicator{countText: "NEW", overflowCount: 99}, indicatorCount, "NEW"},
		{"文本计数 0 隐藏", Indicator{countText: "0", overflowCount: 99}, indicatorHidden, ""},
		{"文本计数 0 + showZero", Indicator{countText: "0", showZero: true, overflowCount: 99}, indicatorCount, "0"},
		{"dot 无计数显示", Indicator{dot: true, overflowCount: 99}, indicatorDot, ""},
		{"dot + 计数非 0 显示点", Indicator{dot: true, count: 5, countSet: true, overflowCount: 99}, indicatorDot, ""},
		{"dot + 计数 0 隐藏", Indicator{dot: true, count: 0, countSet: true, overflowCount: 99}, indicatorHidden, ""},
		{"dot + 计数 0 + showZero 显示 0", Indicator{dot: true, count: 0, countSet: true, showZero: true, overflowCount: 99}, indicatorCount, "0"},
		{"状态点无计数", Indicator{status: IndicatorStatusSuccess, text: "Success", overflowCount: 99}, indicatorStatus, "Success"},
		{"状态点 + 计数被忽略", Indicator{status: IndicatorStatusSuccess, count: 3, countSet: true, overflowCount: 99}, indicatorCount, "3"},
		{"状态点 + 计数 0 且隐藏时生效", Indicator{status: IndicatorStatusError, count: 0, countSet: true, overflowCount: 99}, indicatorStatus, ""},
		{"颜色单独触发状态点", Indicator{color: IndicatorPresetColor("green"), overflowCount: 99}, indicatorStatus, ""},
		{"状态点 + dot 时状态优先", Indicator{status: IndicatorStatusWarning, dot: true, overflowCount: 99}, indicatorStatus, ""},
	}
	for _, c := range cases {
		mode, text := c.b.evaluate()
		if mode != c.mode || text != c.text {
			t.Errorf("%s: evaluate = (%d, %q), want (%d, %q)", c.name, mode, text, c.mode, c.text)
		}
	}
}

func TestIndicatorDisplayText(t *testing.T) {
	b := &Indicator{count: 120, countSet: true, overflowCount: 99}
	if got := b.DisplayText(); got != "99+" {
		t.Fatalf("DisplayText = %q, want 99+", got)
	}
	b.SetDot(true)
	if got := b.DisplayText(); got != "" {
		t.Fatalf("dot DisplayText = %q, want 空串", got)
	}
}

func TestIndicatorPillWidth(t *testing.T) {
	cases := []struct {
		n     int
		textW int32
		h     int32
		want  int32
	}{
		{1, 7, 20, 20},
		{2, 14, 20, 30},
		{3, 20, 20, 36},
		{1, 7, 14, 14},
		{2, 14, 14, 30},
		{3, 20, 14, 36},
		{0, 0, 20, 20},
	}
	for _, c := range cases {
		if got := indicatorPillWidth(c.n, c.textW, c.h); got != c.want {
			t.Errorf("indicatorPillWidth(%d,%d,%d) = %d, want %d", c.n, c.textW, c.h, got, c.want)
		}
	}
}

func TestIndicatorWrappedBands(t *testing.T) {
	// 计数 20 高 / 20 宽: 半宽 + 环 = 11, 上下对称留 11
	b := &Indicator{overflowCount: 99}
	m := indicatorMetrics{mode: indicatorCount, text: "5", pillW: 20, pillH: 20}
	l, top, r, bt := b.wrappedBands(m)
	if l != 0 || top != 11 || r != 11 || bt != 11 {
		t.Fatalf("count bands = (%d,%d,%d,%d), want (0,11,11,11)", l, top, r, bt)
	}
	// 小号 14 高: 半高 7 + 环 = 8
	m = indicatorMetrics{mode: indicatorCount, text: "5", pillW: 14, pillH: 14}
	if _, top, _, bt = b.wrappedBands(m); top != 8 || bt != 8 {
		t.Fatalf("small bands = %d/%d, want 8/8", top, bt)
	}
	// 小红点 6: 半径 3 + 环 = 4
	m = indicatorMetrics{mode: indicatorDot}
	if l, top, r, bt = b.wrappedBands(m); l != 0 || top != 4 || r != 4 || bt != 4 {
		t.Fatalf("dot bands = (%d,%d,%d,%d), want (0,4,4,4)", l, top, r, bt)
	}
	// 隐藏: 全部 0
	if l, top, r, bt = b.wrappedBands(indicatorMetrics{mode: indicatorHidden}); l != 0 || top != 0 || r != 0 || bt != 0 {
		t.Fatalf("hidden bands = (%d,%d,%d,%d), want 0", l, top, r, bt)
	}
	// 状态点带文字: 右带至少 8 + 文字宽
	st := &Indicator{status: IndicatorStatusSuccess}
	m = indicatorMetrics{mode: indicatorStatus, text: "Success", statusTextW: 50}
	if _, _, r, _ = st.wrappedBands(m); r != 58 {
		t.Fatalf("status text right band = %d, want 58", r)
	}
	// processing 给扩散环留 8 半宽
	pr := &Indicator{status: IndicatorStatusProcessing}
	m = indicatorMetrics{mode: indicatorStatus}
	if _, top, r, _ = pr.wrappedBands(m); top != 8 || r != 8 {
		t.Fatalf("processing bands = top %d right %d, want 8/8", top, r)
	}
}

func TestIndicatorBandsOffset(t *testing.T) {
	b := &Indicator{overflowCount: 99, dx: 6, dy: 4}
	m := indicatorMetrics{mode: indicatorCount, pillW: 20, pillH: 20}
	l, top, r, bt := b.wrappedBands(m)
	if l != 0 || r != 17 || top != 7 || bt != 7 {
		t.Fatalf("offset bands = (%d,%d,%d,%d), want (0,7,17,7)", l, top, r, bt)
	}
	// 负 dx 收窄右带, 为正 clamp 到 0; 负 dy 增加上下带
	b = &Indicator{overflowCount: 99, dx: -20, dy: -5}
	l, top, r, bt = b.wrappedBands(m)
	if r != 0 || top != 16 || bt != 16 {
		t.Fatalf("negative offset bands = (%d,%d,%d,%d), want (0,16,0,16)", l, top, r, bt)
	}
}

func TestIndicatorStandaloneSize(t *testing.T) {
	if w, h := standaloneSize(indicatorMetrics{mode: indicatorCount, pillW: 20, pillH: 20}); w != 22 || h != 22 {
		t.Fatalf("count standalone = %dx%d, want 22x22", w, h)
	}
	if w, h := standaloneSize(indicatorMetrics{mode: indicatorCount, pillW: 14, pillH: 14}); w != 16 || h != 16 {
		t.Fatalf("small standalone = %dx%d, want 16x16", w, h)
	}
	if w, h := standaloneSize(indicatorMetrics{mode: indicatorDot}); w != 8 || h != 8 {
		t.Fatalf("dot standalone = %dx%d, want 8x8", w, h)
	}
	if w, h := standaloneSize(indicatorMetrics{mode: indicatorStatus, text: "Success", statusTextW: 40}); w != 59 || h != 20 {
		t.Fatalf("status standalone = %dx%d, want 59x20", w, h)
	}
	if w, h := standaloneSize(indicatorMetrics{mode: indicatorStatus}); w != 16 || h != 20 {
		t.Fatalf("status dot standalone = %dx%d, want 16x20", w, h)
	}
	if w, h := standaloneSize(indicatorMetrics{mode: indicatorHidden}); w != 0 || h != 0 {
		t.Fatalf("hidden standalone = %dx%d, want 0x0", w, h)
	}
}

func TestIndicatorPresetColor(t *testing.T) {
	names := []string{"blue", "purple", "cyan", "green", "magenta", "pink", "red",
		"orange", "yellow", "volcano", "geekblue", "lime", "gold"}
	for _, n := range names {
		if c := IndicatorPresetColor(n); c.IsNone() {
			t.Errorf("preset %q 返回 None", n)
		}
	}
	if c := IndicatorPresetColor("no-such-color"); !c.IsNone() {
		t.Errorf("未知预设应返回 None, got %v", c)
	}
	if IndicatorPresetColor("pink") != IndicatorPresetColor("magenta") {
		t.Errorf("pink 与 magenta 应同色")
	}
}

func TestIndicatorContrastText(t *testing.T) {
	if got := indicatorContrastText(xui.Hex("#fadb14")); got != xui.RGBA(0x0a, 0x0a, 0x0a, 255) {
		t.Errorf("亮底应挑深色文字, got %v", got)
	}
	if got := indicatorContrastText(xui.Hex("#1677ff")); got != xui.RGBA(0xfa, 0xfa, 0xfa, 255) {
		t.Errorf("暗底应挑浅色文字, got %v", got)
	}
}
