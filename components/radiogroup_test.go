package ui

import "testing"

func TestRadioNextEnabled(t *testing.T) {
	enabled := []bool{true, false, true, true, false}
	cases := []struct {
		name    string
		enabled []bool
		from    int
		dir     int
		want    int
	}{
		{"next skips disabled", enabled, 0, 1, 2},
		{"next reaches last", enabled, 2, 1, 3},
		{"next wraps", enabled, 3, 1, 0},
		{"prev wraps", enabled, 0, -1, 3},
		{"home", enabled, -1, 1, 0},
		{"end", enabled, len(enabled), -1, 3},
		{"only current enabled", []bool{false, true, false}, 1, 1, 1},
		{"all disabled", []bool{false, false}, 0, 1, -1},
		{"empty", nil, 0, 1, -1},
		{"zero dir", enabled, 0, 0, -1},
	}
	for _, c := range cases {
		if got := radioNextEnabled(c.enabled, c.from, c.dir); got != c.want {
			t.Errorf("%s: radioNextEnabled(%v, %d, %d) = %d, want %d",
				c.name, c.enabled, c.from, c.dir, got, c.want)
		}
	}
}

func TestRadioGroupVetoAndReadOnly(t *testing.T) {
	g := &RadioGroup{}
	if g.ReadOnly() {
		t.Fatal("新建组默认不是只读")
	}
	if !g.allowChange("a") {
		t.Fatal("没有 OnValueChangeVeto 时一律放行")
	}
	g.OnValueChangeVeto(func(v string) bool { return v == "keep" })
	if !g.allowChange("keep") {
		t.Fatal("keep 应放行")
	}
	if g.allowChange("other") {
		t.Fatal("other 应被否决")
	}
	WithRadioGroupReadOnly()(g)
	if !g.ReadOnly() {
		t.Fatal("WithRadioGroupReadOnly 未生效")
	}
}

func TestRadioButtonSpecAndGroupOptions(t *testing.T) {
	if got := radioButtonSpecOf(RadioButtonSizeSmall).height; got != 28 {
		t.Errorf("Small height = %d, want 28", got)
	}
	if got := radioButtonSpecOf(RadioButtonSizeMedium).height; got != 32 {
		t.Errorf("Medium height = %d, want 32", got)
	}
	if got := radioButtonSpecOf(RadioButtonSizeLarge).height; got != 36 {
		t.Errorf("Large height = %d, want 36", got)
	}

	g := &RadioGroup{spacing: 12}
	WithRadioGroupItems(RadioItem{Value: "a", Text: "A"}, RadioItem{Value: "b", Disabled: true})(g)
	WithRadioGroupBlock()(g)
	WithRadioGroupOptionType(RadioOptionTypeButton)(g)
	WithRadioGroupButtonStyle(RadioButtonStyleSolid)(g)
	WithRadioGroupSize(RadioButtonSizeLarge)(g)
	if len(g.pendingItems) != 2 || g.pendingItems[1].Value != "b" || !g.pendingItems[1].Disabled {
		t.Fatalf("WithRadioGroupItems 暂存错误: %+v", g.pendingItems)
	}
	if !g.Block() || g.OptionType() != RadioOptionTypeButton ||
		g.ButtonStyle() != RadioButtonStyleSolid || g.Size() != RadioButtonSizeLarge {
		t.Fatalf("组选项未生效: block=%v type=%v style=%v size=%v",
			g.Block(), g.OptionType(), g.ButtonStyle(), g.Size())
	}
	if got := g.effectiveSpacing(); got != 0 {
		t.Errorf("按钮样式间距应为 0, got %d", got)
	}
	g.optionType = RadioOptionTypeDefault
	if got := g.effectiveSpacing(); got != 12 {
		t.Errorf("默认形态间距应为 12, got %d", got)
	}

	var zero *RadioGroup
	if zero.Block() || zero.OptionType() != RadioOptionTypeDefault ||
		zero.ButtonStyle() != RadioButtonStyleOutline || zero.Size() != RadioButtonSizeMedium ||
		zero.effectiveSpacing() != 0 {
		t.Fatal("nil 组的 getter 应返回零值安全默认")
	}
}

func TestRadioItemOptionsAndEffectiveModes(t *testing.T) {
	r := &Radio{}
	WithRadioButton()(r)
	WithRadioButtonStyle(RadioButtonStyleSolid)(r)
	WithRadioButtonSize(RadioButtonSizeSmall)(r)
	WithRadioDisabled()(r)
	if !r.button || r.buttonStyle != RadioButtonStyleSolid || r.size != RadioButtonSizeSmall || !r.disabled {
		t.Fatalf("条目选项未生效: %+v", r)
	}
	if !r.inButtonMode() || r.effectiveButtonStyle() != RadioButtonStyleSolid ||
		r.effectiveButtonSize() != RadioButtonSizeSmall {
		t.Fatal("独立按钮条目应使用自身选项")
	}

	grp := &RadioGroup{optionType: RadioOptionTypeButton, buttonStyle: RadioButtonStyleOutline,
		size: RadioButtonSizeLarge}
	grp.items = []*Radio{r}
	grp.syncGroupState()
	if r.effectiveButtonStyle() != RadioButtonStyleOutline || r.effectiveButtonSize() != RadioButtonSizeLarge {
		t.Fatal("加入按钮样式组后应由组选项接管风格与尺寸")
	}
	grp.optionType = RadioOptionTypeDefault
	grp.syncGroupState()
	if !r.inButtonMode() {
		t.Fatal("条目自身 WithRadioButton 在默认组里仍应保持按钮样式")
	}
	if r.effectiveButtonStyle() != RadioButtonStyleSolid || r.effectiveButtonSize() != RadioButtonSizeSmall {
		t.Fatal("默认组不应接管按钮样式选项")
	}

	var nr *Radio
	if nr.inButtonMode() || nr.effectiveButtonStyle() != RadioButtonStyleOutline ||
		nr.effectiveButtonSize() != RadioButtonSizeMedium || nr.centerContent() {
		t.Fatal("nil Radio 的模式查询应返回安全默认")
	}
}
