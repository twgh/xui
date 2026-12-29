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
