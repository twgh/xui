package ui

import (
	"testing"

	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xui"
)

// 只读/否决/加载/文案等判定是纯字段逻辑(不需要 GUI), 直接测。

func TestSwitchReadOnlyOption(t *testing.T) {
	sw := &Switch{}
	if sw.ReadOnly() {
		t.Fatal("新建开关默认不是只读")
	}
	WithSwitchReadOnly()(sw)
	if !sw.ReadOnly() {
		t.Fatal("WithSwitchReadOnly 未生效")
	}
}

func TestSwitchAllowChange(t *testing.T) {
	sw := &Switch{}
	if !sw.allowChange(true) || !sw.allowChange(false) {
		t.Fatal("没有 OnCheckedChange 时两个方向都放行")
	}
	sw.OnCheckedChange(func(checked bool) bool { return checked }) // 只允许"选中", 拒绝"取消"
	if !sw.allowChange(true) {
		t.Fatal("勾选方向应放行")
	}
	if sw.allowChange(false) {
		t.Fatal("取消方向应被否决")
	}
}

func TestSwitchLoadingOptionAndBlocked(t *testing.T) {
	sw := &Switch{}
	if sw.Loading() {
		t.Fatal("新建开关默认不是加载态")
	}
	WithSwitchLoading()(sw)
	if !sw.Loading() {
		t.Fatal("WithSwitchLoading 未生效")
	}
	// 加载中元素同步 / 回调与否决在零值对象上不做事, 但不 panic; Toggle 应是空操作。
	if got := sw.Toggle(); got != sw {
		t.Fatal("Toggle 应返回自身")
	}
	if sw.Loading() != true {
		t.Fatal("加载态字段不应被 Toggle 改动")
	}
	// SetLoading(false) 在无 Button 的纯逻辑对象上也要可靠清除字段。
	sw.SetLoading(false)
	if sw.Loading() {
		t.Fatal("SetLoading(false) 未清除加载态")
	}
}

func TestSwitchChildrenOptionsAndAccessors(t *testing.T) {
	sw := &Switch{}
	WithSwitchCheckedChildren("开启")(sw)
	WithSwitchUnCheckedChildren("关闭")(sw)
	if sw.CheckedChildren() != "开启" || sw.UnCheckedChildren() != "关闭" {
		t.Fatal("文案选项未生效")
	}
	// 无 Button 时 Set*/FitWidth 不应 panic(纯逻辑对象), 字段照常更新。
	sw.SetCheckedChildren("开")
	sw.SetUnCheckedChildren("")
	if sw.CheckedChildren() != "开" || sw.UnCheckedChildren() != "" {
		t.Fatal("Set*Children 未更新字段")
	}
}

func TestSwitchTrackWidth(t *testing.T) {
	for _, size := range []SwitchSize{SwitchDefault, SwitchSm} {
		spec := switchSpecs[size]
		if got := switchTrackWidth(spec, 0); got != spec.w {
			t.Errorf("size %d: 无文案应保持基础宽 %d, got %d", size, spec.w, got)
		}
		if got := switchTrackWidth(spec, -3); got != spec.w {
			t.Errorf("size %d: 负文案宽按无文案处理, got %d", size, got)
		}
		// 极窄文案不应把轨道缩到基础宽以下。
		if got := switchTrackWidth(spec, 1); got < spec.w {
			t.Errorf("size %d: 轨道宽不应小于基础宽 %d, got %d", size, spec.w, got)
		}
		// 常见中文两字宽应把轨道撑开, 且文案区正好容纳该宽度。
		textW := int32(24)
		w := switchTrackWidth(spec, textW)
		want := switchThumbInset + spec.thumb + switchLabelGap + textW + switchLabelFarPad
		if want < spec.w {
			want = spec.w
		}
		if w != want {
			t.Errorf("size %d: 轨道宽 = %d, want %d", size, w, want)
		}
		track := xc.RECT{Left: 0, Top: 0, Right: w, Bottom: spec.h}
		checkedRc, uncheckedRc := switchLabelRegions(track, spec)
		if cw := checkedRc.Right - checkedRc.Left; cw != textW {
			t.Errorf("size %d: 选中文案区宽 = %d, want %d", size, cw, textW)
		}
		if uw := uncheckedRc.Right - uncheckedRc.Left; uw != textW {
			t.Errorf("size %d: 未选文案区宽 = %d, want %d", size, uw, textW)
		}
		if checkedRc.Left != switchLabelFarPad {
			t.Errorf("size %d: 选中区应贴近左端, left=%d", size, checkedRc.Left)
		}
		if uncheckedRc.Right != w-switchLabelFarPad {
			t.Errorf("size %d: 未选区应贴近右端, right=%d want %d", size, uncheckedRc.Right, w-switchLabelFarPad)
		}
		// 两段文案区在静止态可以共享中段(选中 / 未选各占一侧), 但滑动过程中
		// 选中文案向左移出、未选向右移出, 两者始终隔着一个滑块的间距, 不会互相叠字。
		for _, pos := range []float64{0, 0.25, 0.5, 0.75, 1} {
			c := checkedRc
			c.Left += -int32(float64(textW) * (1 - pos))
			c.Right += -int32(float64(textW) * (1 - pos))
			u := uncheckedRc
			u.Left += int32(float64(textW) * pos)
			u.Right += int32(float64(textW) * pos)
			if u.Left <= c.Right {
				t.Errorf("size %d pos=%.2f: 两段文案重叠(选中右缘 %d >= 未选左缘 %d)", size, pos, c.Right, u.Left)
			}
		}
	}
}

func TestSwitchBlendAndLoaderColor(t *testing.T) {
	bg := xui.RGBA(0, 0, 0, 255)
	fg := xui.RGBA(255, 255, 255, 255)
	if got := switchBlend(fg, bg, 1); got != fg {
		t.Fatalf("alpha=1 应保持原色, got %v", got)
	}
	if got := switchBlend(fg, bg, 0.5); got != xui.RGBA(128, 128, 128, 255) {
		t.Fatalf("半透明白叠黑应为中灰, got %v", got)
	}
	// 加载图标应与滑块反差明显: 亮色主题选中用主色、未选用弱化前景; 暗色主题未选用背景色。
	light := xui.Theme{
		Background:      xui.RGBA(255, 255, 255, 255),
		Primary:         xui.RGBA(23, 23, 23, 255),
		MutedForeground: xui.RGBA(115, 115, 115, 255),
	}
	dark := xui.Theme{
		Background: xui.RGBA(10, 10, 10, 255),
		Primary:    xui.RGBA(229, 229, 229, 255),
	}
	sw := &Switch{}
	if got := sw.loaderColor(&light, true); got != light.Primary {
		t.Errorf("亮色选中加载图标应为主色")
	}
	if got := sw.loaderColor(&light, false); got != light.MutedForeground {
		t.Errorf("亮色未选加载图标应为弱化前景")
	}
	if got := sw.loaderColor(&dark, true); got != dark.Primary {
		t.Errorf("暗色选中加载图标应为主色")
	}
	if got := sw.loaderColor(&dark, false); got != dark.Background {
		t.Errorf("暗色未选加载图标应为背景色")
	}
}
