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
