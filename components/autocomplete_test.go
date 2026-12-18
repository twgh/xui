package ui

import "testing"

func autoCompleteTestCombobox(groups []SelectGroup) *Combobox {
	return &Combobox{
		groups: groups, rows: comboboxTestRows(groups),
		suggest: true, autoHighlight: true,
		picked: map[string]bool{}, built: true, active: -1,
	}
}

// 自由输入建议的过滤: 默认大小写不敏感包含Value / Text, 空输入显示全部,
// 自定义 filter 与关闭过滤都按约定生效; 默认高亮首项可关。
func TestAutoCompleteFilter(t *testing.T) {
	groups := []SelectGroup{{Items: []SelectItem{
		{Value: "next.js", Text: "Next.js"},
		{Value: "svelte", Text: "SvelteKit"},
		{Value: "nuxt", Text: "Nuxt"},
		{Value: "remix", Text: "Remix", Disabled: true},
	}}}
	shownValues := func(c *Combobox) []string {
		var out []string
		for _, r := range c.rows {
			if r.kind == comboboxRowItem && r.shown {
				out = append(out, r.item.Value)
			}
		}
		return out
	}
	eq := func(t *testing.T, got, want []string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("shown = %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("shown = %v, want %v", got, want)
			}
		}
	}

	c := autoCompleteTestCombobox(groups)
	c.applyFilter() // 空输入: 全部显示, 默认高亮首项
	eq(t, shownValues(c), []string{"next.js", "svelte", "nuxt", "remix"})
	assertOnlyRowActive(t, c, 0)

	c.query = "NEXT"
	c.applyFilter() // 大小写不敏感, 匹配 Value / Text
	eq(t, shownValues(c), []string{"next.js"})
	assertOnlyRowActive(t, c, 0)

	c.query = "kit"
	c.applyFilter() // 只命中 Text 也要保留
	eq(t, shownValues(c), []string{"svelte"})
	assertOnlyRowActive(t, c, 1)

	c.query = "zzz"
	c.applyFilter() // 无匹配: 清空高亮(弹层显示空态)
	eq(t, shownValues(c), nil)
	assertOnlyRowActive(t, c, -1)

	// 自定义 filter: 只看 input 是否等于 Value 前缀
	c.suggestFilter = func(input string, it SelectItem) bool {
		return len(it.Value) >= len(input) && it.Value[:len(input)] == input
	}
	c.query = "nu"
	c.applyFilter()
	eq(t, shownValues(c), []string{"nuxt"})

	// 关闭内置过滤: 由 OnSearch / SetItems 决定候选, 全部保留
	c.query = "no-such"
	c.suggestFilterOff = true
	c.applyFilter()
	eq(t, shownValues(c), []string{"next.js", "svelte", "nuxt", "remix"})

	// 关闭默认高亮: 不预亮, ↓ 才点亮首条
	c2 := autoCompleteTestCombobox(groups)
	c2.autoHighlight = false
	c2.query = "n"
	c2.applyFilter()
	assertOnlyRowActive(t, c2, -1)
	c2.moveActive(1)
	assertOnlyRowActive(t, c2, 0)
}

func TestAutoCompleteHasItemsAndClear(t *testing.T) {
	if (&Combobox{}).hasSuggestItems() {
		t.Fatal("空数据不应有候选")
	}
	if (&Combobox{groups: []SelectGroup{{Label: "只有分组标题"}}}).hasSuggestItems() {
		t.Fatal("只有分组标题不算候选")
	}
	if !(&Combobox{groups: []SelectGroup{{Items: []SelectItem{{Value: "a", Disabled: true}}}}}).hasSuggestItems() {
		t.Fatal("禁用条目也算候选(弹层可展示但不可选)")
	}

	c := &Combobox{clear: true, suggest: true}
	if c.clearAvailable() {
		t.Fatal("suggest 空文本不应显示清除钮")
	}
	c.suggestValue = "x"
	if !c.clearAvailable() {
		t.Fatal("suggest 有文本应可清除")
	}
	if (&Combobox{clear: false, suggest: true, suggestValue: "x"}).clearAvailable() {
		t.Fatal("未开 clear 不应可清除")
	}
	normal := &Combobox{clear: true, picked: map[string]bool{}}
	if normal.clearAvailable() {
		t.Fatal("普通 Combobox 无选中项不应可清除")
	}
	normal.picked["a"] = true
	if !normal.clearAvailable() {
		t.Fatal("普通 Combobox 有选中项应可清除")
	}
}
