package ui

import "testing"

func TestNavigationMenuItemActive(t *testing.T) {
	var nilItem *NavigationMenuItem
	if nilItem.Active() {
		t.Fatal("nil item Active() = true, want false")
	}
	nilItem.SetActive(true) // 不应 panic
	(&NavigationMenuItem{}).SetActive(true)

	it := &navItem{kind: navKindLink, title: "文档"}
	item := &NavigationMenuItem{it: it}
	if item.Active() {
		t.Fatal("新项默认不应为当前页")
	}
	if got := item.SetActive(true); got != item {
		t.Fatal("SetActive 应返回自身以支持链式调用")
	}
	if !item.Active() || !it.active {
		t.Fatal("SetActive(true) 后应标记为当前页")
	}
	item.SetActive(true)
	if !item.Active() {
		t.Fatal("重复 SetActive(true) 应保持当前页")
	}
	item.SetActive(false)
	if item.Active() || it.active {
		t.Fatal("SetActive(false) 后应取消当前页")
	}
}

func TestNavOverflowMoveHover(t *testing.T) {
	n := &NavigationMenu{ovfRows: []navOvfRow{
		{idx: 0, it: &navItem{title: "A"}},
		{idx: 1, it: &navItem{title: "B", disabled: true}},
		{idx: 2, it: &navItem{title: "C"}},
	}, ovfHover: -1}
	n.moveOvfHover(1)
	if n.ovfHover != 0 {
		t.Fatalf("从无高亮向下应落在首行, got %d", n.ovfHover)
	}
	n.moveOvfHover(1)
	if n.ovfHover != 2 {
		t.Fatalf("向下应跳过禁用行到第 3 行, got %d", n.ovfHover)
	}
	n.moveOvfHover(1)
	if n.ovfHover != 0 {
		t.Fatalf("到末尾应循环回首行, got %d", n.ovfHover)
	}
	n.moveOvfHover(-1)
	if n.ovfHover != 2 {
		t.Fatalf("向上应循环到末行, got %d", n.ovfHover)
	}
}

func TestNavItemsSame(t *testing.T) {
	a, b := &navItem{title: "A"}, &navItem{title: "B"}
	if !navItemsSame(nil, nil) || !navItemsSame([]*navItem{a, b}, []*navItem{a, b}) {
		t.Fatal("相同列表应返回 true")
	}
	if navItemsSame([]*navItem{a}, []*navItem{a, b}) || navItemsSame([]*navItem{a}, []*navItem{b}) {
		t.Fatal("长度或元素不同应返回 false")
	}
}
