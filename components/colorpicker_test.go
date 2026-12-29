package ui

import (
	"reflect"
	"testing"
)

// TestColorPickerChangeComplete 固定 CP2 的语义: 拖动过程只回调 OnChange, 松手回调一次
// OnChangeComplete; 值没变的拖动不回调完成事件; 程序化 SetValue 不回调.
func TestColorPickerChangeComplete(t *testing.T) {
	c := &ColorPicker{}
	var changes, completes []string
	c.onChange = func(hex string) { changes = append(changes, hex) }
	c.onComplete = func(hex string) { completes = append(completes, hex) }

	c.setHSV(0, 1, 1, true)
	c.setHSV(120, 1, 1, true)
	if len(completes) != 0 {
		t.Fatalf("拖动中不应回调 OnChangeComplete, got %v", completes)
	}
	if len(changes) != 2 || changes[0] != "#ff0000" || changes[1] != "#00ff00" {
		t.Fatalf("拖动中 OnChange = %v, want [#ff0000 #00ff00]", changes)
	}
	if c.Value() != "#00ff00" {
		t.Fatalf("Value() = %q, want #00ff00", c.Value())
	}

	c.endDrag()
	if len(completes) != 1 || completes[0] != "#00ff00" {
		t.Fatalf("松手后 OnChangeComplete = %v, want [#00ff00]", completes)
	}
	c.endDrag()
	if len(completes) != 1 {
		t.Fatalf("重复 endDrag 不应再回调, got %v", completes)
	}

	// 同色拖动: OnChange 仍回调(现有语义), 但不算改过色, 松手不回调完成事件
	c.setHSV(120, 1, 1, true)
	if len(changes) != 3 {
		t.Fatalf("同色拖动 OnChange 次数 = %d, want 3", len(changes))
	}
	c.endDrag()
	if len(completes) != 1 {
		t.Fatalf("值未变不应回调 OnChangeComplete, got %v", completes)
	}

	// 程序化 SetValue 不触发任何回调
	c.SetValue("#123456")
	if len(changes) != 3 || len(completes) != 1 {
		t.Fatalf("SetValue 不应回调: changes=%v completes=%v", changes, completes)
	}
}

// TestColorPickerClear 固定 CP3 的语义: 清除钮回调顺序 OnChange("") → OnClear, 清空后
// 值 / 状态归位; 空值重复清不回调; 构造选项默认关、不传参开启.
func TestColorPickerClear(t *testing.T) {
	c := &ColorPicker{}
	WithColorPickerClear()(c)
	if !c.clear {
		t.Fatal("WithColorPickerClear() 应开启清除钮")
	}
	WithColorPickerClear(false)(c)
	if c.clear {
		t.Fatal("WithColorPickerClear(false) 应关闭清除钮")
	}
	WithColorPickerClear(true)(c)
	if !c.clear {
		t.Fatal("WithColorPickerClear(true) 应开启清除钮")
	}

	var seq []string
	c.value = "#3b82f6"
	c.onChange = func(hex string) { seq = append(seq, "change:"+hex) }
	c.onClear = func() { seq = append(seq, "clear") }
	c.clearByUser()
	if want := []string{"change:", "clear"}; !reflect.DeepEqual(seq, want) {
		t.Fatalf("清空回调顺序 = %v, want %v", seq, want)
	}
	if c.Value() != "" || c.lastSynced != "" {
		t.Fatalf("清空后 Value()=%q lastSynced=%q, want 空", c.Value(), c.lastSynced)
	}
	c.clearByUser()
	if len(seq) != 2 {
		t.Fatalf("空值重复清除不应回调, got %v", seq)
	}
	// 程序化 SetValue("") 只清值不回调
	c.SetValue("#ff0000")
	seq = nil
	c.SetValue("")
	if len(seq) != 0 || c.Value() != "" {
		t.Fatalf("SetValue(\"\") 不应回调: seq=%v value=%q", seq, c.Value())
	}
}

// TestColorPickerClearGeometry 固定清除钮几何: 32 高 24×24、sm 28 高 20×20, 靠右贴边距 6
// (替代 chevron, 与箭头同中心).
func TestColorPickerClearGeometry(t *testing.T) {
	cases := []struct {
		h    int32
		size int32
	}{
		{32, 24}, {28, 20}, {24, 16}, {40, 24},
	}
	for _, c := range cases {
		if got := colorPickerButtonSize(c.h); got != c.size {
			t.Errorf("colorPickerButtonSize(%d) = %d, want %d", c.h, got, c.size)
		}
	}
	rc := colorPickerClearRect(232, 32)
	want := [4]int32{202, 4, 226, 28}
	if got := [4]int32{rc.Left, rc.Top, rc.Right, rc.Bottom}; got != want {
		t.Errorf("clearRect(232,32) = %v, want %v", got, want)
	}
	rc = colorPickerClearRect(232, 28)
	want = [4]int32{206, 4, 226, 24}
	if got := [4]int32{rc.Left, rc.Top, rc.Right, rc.Bottom}; got != want {
		t.Errorf("clearRect(232,28) = %v, want %v", got, want)
	}
}

// TestColorPickerDisabledAndField 固定 CP13 / CP14 的语义: 禁用开关与 Field 级联只改禁用,
// 不画校验红态; FieldValue 返回当前 #rrggbb / 空串.
func TestColorPickerDisabledAndField(t *testing.T) {
	c := &ColorPicker{value: "#3b82f6"}
	if c.Disabled() || c.FieldDisabled() {
		t.Fatal("默认应为启用态")
	}
	if c.FieldValue() != "#3b82f6" {
		t.Fatalf("FieldValue() = %q, want #3b82f6", c.FieldValue())
	}
	c.SetDisabled(true)
	if !c.Disabled() || !c.FieldDisabled() {
		t.Fatal("SetDisabled(true) 后应为禁用态")
	}
	c.SetDisabled(false)
	if c.Disabled() || c.FieldDisabled() {
		t.Fatal("SetDisabled(false) 后应恢复启用")
	}

	// Field 级联: invalid 不改变禁用; disabled 级联; 解禁后恢复
	c.SetFieldState(true, true)
	if !c.Disabled() {
		t.Fatal("SetFieldState 的 disabled 应级联")
	}
	c.SetFieldState(true, false)
	if c.Disabled() {
		t.Fatal("SetFieldState(invalid=true, disabled=false) 应解除禁用")
	}
	c.value = ""
	if c.FieldValue() != "" {
		t.Fatalf("空值 FieldValue() = %q, want 空串", c.FieldValue())
	}

	// nil 安全
	var nilCP *ColorPicker
	if nilCP.Disabled() || nilCP.FieldValue() != "" || !nilCP.FieldDisabled() {
		t.Fatal("nil 接收者的禁用 / 值查询应安全")
	}
	if nilCP.SetDisabled(true) != nil || nilCP.OnClear(func() {}) != nil ||
		nilCP.OnOpenChange(func(bool) {}) != nil || nilCP.OnChangeComplete(func(string) {}) != nil {
		t.Fatal("nil 接收者的链式方法应返回 nil 且不 panic")
	}
}

// TestColorPickerOptions 固定批次 B 的构造选项与开合回调装配.
func TestColorPickerOptions(t *testing.T) {
	c := &ColorPicker{}
	WithColorPickerSize(SelectSizeSm)(c)
	if c.size != SelectSizeSm {
		t.Fatalf("size = %v, want sm", c.size)
	}
	WithColorPickerDisabled()(c)
	if !c.disabled {
		t.Fatal("WithColorPickerDisabled 应置 disabled")
	}
	WithColorPickerDefaultOpen()(c)
	if !c.defaultOpen {
		t.Fatal("WithColorPickerDefaultOpen 应置 defaultOpen")
	}
	opened := false
	WithColorPickerOnOpenChange(func(open bool) { opened = open })(c)
	if c.onOpen == nil {
		t.Fatal("WithColorPickerOnOpenChange 应写入回调")
	}
	c.onOpen(true)
	if !opened {
		t.Fatal("OnOpenChange 回调应被调用")
	}
	// 禁用 / 未建元素时 Open 早退, 不触发开合回调
	c.onOpen = func(bool) { t.Fatal("禁用时 Open 不应触发 OnOpenChange") }
	c.Open()
	c.Close()
}

// TestColorPickerHexNormalize 固定 hex 规整 / 解析: 3 / 4 / 6 / 8 位均接受并规整为小写,
// 非法输入返回空串; 8 位带 alpha 解析.
func TestColorPickerHexNormalize(t *testing.T) {
	cases := map[string]string{
		"#fff":      "#ffffff",
		"ABC":       "#aabbcc",
		"#abcd":     "#aabbccdd",
		"#3B82F6":   "#3b82f6",
		"3b82f680":  "#3b82f680",
		"  #FFF  ":  "#ffffff",
		"#12":       "",
		"#gggggg":   "",
		"notacolor": "",
		"":          "",
	}
	for in, want := range cases {
		if got := normalizeHex(in); got != want {
			t.Errorf("normalizeHex(%q) = %q, want %q", in, got, want)
		}
	}
	col, ok := colorPickerParse("#3b82f680")
	if !ok {
		t.Fatal("colorPickerParse(#3b82f680) 应成功")
	}
	r, g, b, a := col.RGBA()
	if r != 0x3b || g != 0x82 || b != 0xf6 || a != 0x80 {
		t.Fatalf("parse RGBA = %02x%02x%02x%02x, want 3b82f680", r, g, b, a)
	}
	col, ok = colorPickerParse("#fff")
	if !ok {
		t.Fatal("colorPickerParse(#fff) 应成功")
	}
	if r, g, b, a := col.RGBA(); r != 255 || g != 255 || b != 255 || a != 255 {
		t.Fatalf("parse #fff = %02x%02x%02x%02x, want ffffffff", r, g, b, a)
	}
	if _, ok := colorPickerParse("#xyz"); ok {
		t.Fatal("非法 hex 不应解析成功")
	}
}

// TestColorPickerAlpha 固定透明度语义: 开启时值恒为 8 位(#rrggbbaa, 6 位补 ff),
// 关闭时恒为 6 位(丢 alpha); setAlpha 更新值与回调, 松手走完成事件.
func TestColorPickerAlpha(t *testing.T) {
	off := &ColorPicker{}
	if got := off.normValue("#3b82f680"); got != "#3b82f6" {
		t.Fatalf("关闭透明度 normValue = %q, want #3b82f6", got)
	}
	if off.Alpha() != 255 {
		t.Fatalf("关闭透明度 Alpha() = %d, want 255", off.Alpha())
	}
	off.setAlpha(10, true) // 关闭时无效
	if off.value != "" {
		t.Fatalf("关闭透明度 setAlpha 不应改值, got %q", off.value)
	}

	c := &ColorPicker{alphaOn: true, alpha: 255}
	if got := c.normValue("#3b82f6"); got != "#3b82f6ff" {
		t.Fatalf("开启透明度 6 位输入 = %q, want #3b82f6ff", got)
	}
	if got := c.normValue("#3b82f680"); got != "#3b82f680" {
		t.Fatalf("开启透明度 8 位输入 = %q, want #3b82f680", got)
	}
	c.SetValue("#ff0000")
	if c.Value() != "#ff0000ff" || c.Alpha() != 255 {
		t.Fatalf("SetValue(#ff0000) -> %q alpha=%d, want #ff0000ff / 255", c.Value(), c.Alpha())
	}
	c.SetValue("#00ff0080")
	if c.Value() != "#00ff0080" || c.Alpha() != 128 {
		t.Fatalf("SetValue(#00ff0080) -> %q alpha=%d, want #00ff0080 / 128", c.Value(), c.Alpha())
	}

	// setAlpha: 改值 + OnChange, 松手 endDrag 回调一次完成事件
	c = &ColorPicker{alphaOn: true, alpha: 255}
	c.h, c.s, c.v = 0, 1, 1
	c.value, c.lastSynced = "#ff0000ff", "#ff0000ff"
	var changes, completes []string
	c.onChange = func(hex string) { changes = append(changes, hex) }
	c.onComplete = func(hex string) { completes = append(completes, hex) }
	c.setAlpha(128, true)
	if c.Value() != "#ff000080" || c.Alpha() != 128 {
		t.Fatalf("setAlpha(128) -> %q alpha=%d, want #ff000080 / 128", c.Value(), c.Alpha())
	}
	if len(changes) != 1 || changes[0] != "#ff000080" {
		t.Fatalf("setAlpha OnChange = %v, want [#ff000080]", changes)
	}
	if len(completes) != 0 {
		t.Fatalf("setAlpha 过程中不应回调完成事件, got %v", completes)
	}
	c.endDrag()
	if len(completes) != 1 || completes[0] != "#ff000080" {
		t.Fatalf("endDrag OnChangeComplete = %v, want [#ff000080]", completes)
	}
}

// TestColorPickerFormat 固定编码格式切换: 默认 HEX, 格式名, 切换回调只在真变化时触发,
// 程序化 SetFormat 不回调, 非法枚举回落到 HEX; 锁定格式选项.
func TestColorPickerFormat(t *testing.T) {
	if ColorFormatHex.String() != "HEX" || ColorFormatRGB.String() != "RGB" || ColorFormatHSB.String() != "HSB" {
		t.Fatal("ColorFormat.String 应返回 HEX / RGB / HSB")
	}
	c := &ColorPicker{}
	if c.Format() != ColorFormatHex {
		t.Fatalf("默认格式 = %v, want HEX", c.Format())
	}
	var got []ColorFormat
	c.onFormat = func(f ColorFormat) { got = append(got, f) }
	WithColorPickerFormat(ColorFormatHSB)(c)
	if c.Format() != ColorFormatHSB {
		t.Fatalf("WithColorPickerFormat(HSB) -> %v", c.Format())
	}
	c.applyFormat(ColorFormatRGB, true)
	c.applyFormat(ColorFormatRGB, true)  // 同格式不重复回调
	c.applyFormat(ColorFormat(99), true) // 非法回落 HEX
	if c.Format() != ColorFormatHex {
		t.Fatalf("非法格式应回落到 HEX, got %v", c.Format())
	}
	if want := []ColorFormat{ColorFormatRGB, ColorFormatHex}; !reflect.DeepEqual(got, want) {
		t.Fatalf("OnFormatChange = %v, want %v", got, want)
	}
	c.SetFormat(ColorFormatHSB)
	if c.Format() != ColorFormatHSB || len(got) != 2 {
		t.Fatalf("SetFormat 应改格式且不回调: format=%v calls=%v", c.Format(), got)
	}
	WithColorPickerDisabledFormat()(c)
	if !c.formatLocked {
		t.Fatal("WithColorPickerDisabledFormat() 应锁定格式")
	}
	WithColorPickerDisabledFormat(false)(c)
	if c.formatLocked {
		t.Fatal("WithColorPickerDisabledFormat(false) 应解除锁定")
	}
	WithColorPickerOnFormatChange(func(ColorFormat) {})(c)
	if c.onFormat == nil {
		t.Fatal("WithColorPickerOnFormatChange 应写入回调")
	}
}

// TestColorPickerPresetGroups 固定分组预设: 规整 / DefaultOpen / 折叠重算高度 /
// 可见圆点列表 / 与扁平预设二选一 / 圆点命中.
func TestColorPickerPresetGroups(t *testing.T) {
	c := &ColorPicker{}
	WithColorPickerPresetGroups([]ColorPickerPresetGroup{
		{Label: "主色", DefaultOpen: true, Colors: []string{"#FF0000", "#0f0", "zzz"}},
		{Label: "空组", Colors: []string{"zzz"}},
		{Label: "中性", Colors: []string{"#000", "#fff"}},
	})(c)
	if len(c.groups) != 2 {
		t.Fatalf("分组数 = %d, want 2(空组应被过滤)", len(c.groups))
	}
	if !c.groupOpen[0] || c.groupOpen[1] {
		t.Fatalf("groupOpen = %v, want [true false]", c.groupOpen)
	}
	if c.groups[0].Colors[0] != "#ff0000" || c.groups[0].Colors[1] != "#00ff00" {
		t.Fatalf("分组色未规整: %v", c.groups[0].Colors)
	}
	if len(c.presets) != 0 {
		t.Fatalf("分组模式应清空扁平预设, got %v", c.presets)
	}
	// 第 1 组展开: 头 24 + 一行圆点块 30 = 54; 组间 4; 第 2 组折叠: 24 → 82
	if got := c.presetHeight(); got != 82 {
		t.Fatalf("presetHeight(展开/折叠) = %d, want 82", got)
	}
	if got := c.visiblePresets(); !reflect.DeepEqual(got, []string{"#ff0000", "#00ff00"}) {
		t.Fatalf("visiblePresets = %v, want [#ff0000 #00ff00]", got)
	}
	c.togglePresetGroup(1)
	if got := c.presetHeight(); got != 54+4+54 {
		t.Fatalf("展开两组后 presetHeight = %d, want 112", got)
	}
	if got := len(c.visiblePresets()); got != 4 {
		t.Fatalf("两组展开可见圆点 = %d, want 4", got)
	}
	c.togglePresetGroup(0)
	if got := c.presetHeight(); got != 24+4+54 {
		t.Fatalf("折叠第 1 组后 presetHeight = %d, want 82", got)
	}
	c.togglePresetGroup(9) // 越界安全
	// 扁平预设与分组二选一: 后调用的生效
	WithColorPickerPresets([]string{"#123456"})(c)
	if len(c.groups) != 0 || len(c.presets) != 1 || c.presets[0] != "#123456" {
		t.Fatalf("WithColorPickerPresets 应清掉分组: groups=%v presets=%v", c.groups, c.presets)
	}
	WithColorPickerPresetGroups([]ColorPickerPresetGroup{{Label: "G", Colors: []string{"#fff"}}})(c)
	if len(c.groups) != 1 || len(c.presets) != 0 {
		t.Fatalf("WithColorPickerPresetGroups 应清掉扁平预设: groups=%v presets=%v", c.groups, c.presets)
	}

	// presetDotAt: 208 宽 / 每行 5 个 → 第 1 列圆心 (21,15)
	if got := presetDotAt(208, 21, 15, 5); got != 0 {
		t.Fatalf("presetDotAt 第 0 个 = %d, want 0", got)
	}
	if got := presetDotAt(208, 21+41, 15, 5); got != 1 {
		t.Fatalf("presetDotAt 第 1 个 = %d, want 1", got)
	}
	if got := presetDotAt(208, 0, 0, 5); got != -1 {
		t.Fatalf("presetDotAt 空白 = %d, want -1", got)
	}
	if got := presetDotAt(208, 21, 15, 0); got != -1 {
		t.Fatalf("presetDotAt 空列表 = %d, want -1", got)
	}
}

// TestColorPickerPopupGeometry 固定弹层尺寸(透明度行 / 分组折叠)与定位 / 紧凑 / 焦点选项装配.
func TestColorPickerPopupGeometry(t *testing.T) {
	c := &ColorPicker{width: colorPickerWidth, presets: append([]string(nil), colorPickerDefaultPresets...)}
	// 宽 296; 高 = 24(内边距) + 156(SV) + 10 + 28(单滑块行 = 小预览块高) + 10 + 58(两行圆点) + 10 + 32(输入行)
	if w, h := c.popupSize(); w != 296 || h != 328 {
		t.Fatalf("默认 popupSize = %dx%d, want 296x328", w, h)
	}
	c.alphaOn = true
	// 滑块行左侧 = 色相 22 + 间距 10 + 透明度条 22 = 54, 高过预览块 44 → 行高 54; 328 + 54 - 28 = 354
	if _, h := c.popupSize(); h != 328+54-28 {
		t.Fatalf("开启透明度 popupSize 高 = %d, want 354", h)
	}
	c.widthSet = true
	c.width = 200
	if w := c.popupWidth(); w != colorPickerPopupW {
		t.Fatalf("弹层宽不随触发区宽度变: popupWidth = %d, want %d", w, colorPickerPopupW)
	}
	c.widthSet = false
	if w := c.popupWidth(); w != colorPickerPopupW {
		t.Fatalf("默认 popupWidth = %d, want %d", w, colorPickerPopupW)
	}

	o := &ColorPicker{}
	WithColorPickerHideText()(o)
	if !o.hideText {
		t.Fatal("WithColorPickerHideText 应置 hideText")
	}
	WithColorPickerSide(PopoverSideLeft)(o)
	WithColorPickerAlign(PopoverAlignEnd)(o)
	WithColorPickerSideOffset(12)(o)
	if o.side != PopoverSideLeft || !o.sideSet || o.align != PopoverAlignEnd || !o.alignSet ||
		o.sideOffset != 12 || !o.sideOffsetSet {
		t.Fatalf("定位选项装配失败: side=%v/%v align=%v/%v offset=%d/%v",
			o.side, o.sideSet, o.align, o.alignSet, o.sideOffset, o.sideOffsetSet)
	}
	focused, blurred := false, false
	WithColorPickerOnFocus(func() { focused = true })(o)
	WithColorPickerOnBlur(func() { blurred = true })(o)
	o.OnFocus(func() { focused = true })
	o.OnBlur(func() { blurred = true })
	if o.onFocus != nil {
		o.onFocus()
	}
	if o.onBlur != nil {
		o.onBlur()
	}
	if !focused || !blurred {
		t.Fatal("焦点回调应被调用")
	}
	// nil 接收者安全
	var nilCP *ColorPicker
	if nilCP.Format() != ColorFormatHex || nilCP.Alpha() != 255 {
		t.Fatal("nil 接收者 Format / Alpha 应返回默认值")
	}
	if nilCP.Focus() != nil || nilCP.Blur() != nil || nilCP.SetFormat(ColorFormatRGB) != nil ||
		nilCP.OnFormatChange(func(ColorFormat) {}) != nil || nilCP.OnFocus(func() {}) != nil ||
		nilCP.OnBlur(func() {}) != nil {
		t.Fatal("nil 接收者链式方法应返回 nil")
	}
}

// TestColorPickerSliderFraction 固定滑条端点映射: 指针在 0 得 0, 在最右一列(w-1)得 1,
// 超出夹取; 用 w 作分母会让最右端只能到 99%(255→253).
func TestColorPickerSliderFraction(t *testing.T) {
	cases := []struct {
		x, w int32
		want float64
	}{
		{0, 100, 0},
		{99, 100, 1},
		{100, 100, 1},
		{-5, 100, 0},
		{50, 101, 0.5},
		{0, 1, 0},
		{0, 0, 0},
	}
	for _, c := range cases {
		if got := sliderFraction(c.x, c.w); got != c.want {
			t.Errorf("sliderFraction(%d,%d) = %v, want %v", c.x, c.w, got, c.want)
		}
	}
}
