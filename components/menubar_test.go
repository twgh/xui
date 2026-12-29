package ui

import "testing"

func TestMenubarNextRow(t *testing.T) {
	v := &menubarView{rows: []mbRow{
		{it: &menuItem{kind: menuKindNormal}},
		{it: &menuItem{kind: menuKindSeparator}},
		{it: &menuItem{kind: menuKindNormal, disabled: true}},
		{it: &menuItem{kind: menuKindCheck, checked: true}},
		{it: &menuItem{kind: menuKindLabel, disabled: true}},
	}}
	cases := []struct {
		from, dir, want int
	}{
		{-1, 1, 0}, // 从头开始: 第一项
		{0, 1, 3},  // 跳过分隔线/禁用项
		{3, 1, 0},  // 循环
		{0, -1, 3}, // 反向循环
		{3, -1, 0}, // 反向跳过禁用/标签
		{1, 1, 3},  // 从分隔线继续向后
	}
	for _, c := range cases {
		if got := v.nextRow(c.from, c.dir); got != c.want {
			t.Fatalf("nextRow(%d, %d) = %d, want %d", c.from, c.dir, got, c.want)
		}
	}
}

func TestMenubarRowAt(t *testing.T) {
	v := &menubarView{rows: []mbRow{
		{it: &menuItem{kind: menuKindNormal}, y: 0, h: 32},
		{it: &menuItem{kind: menuKindSeparator}, y: 32, h: 9},
		{it: &menuItem{kind: menuKindNormal, disabled: true}, y: 41, h: 32},
		{it: &menuItem{kind: menuKindSub}, y: 73, h: 32},
	}}
	cases := []struct {
		y, want int32
	}{
		{0, 0},
		{31, 0},
		{32, -1}, // 分隔线不可交互
		{45, -1}, // 禁用项不可交互
		{75, 3},  // 子菜单触发项可交互
		{110, -1},
	}
	for _, c := range cases {
		if got := v.rowAt(c.y); int32(got) != c.want {
			t.Fatalf("rowAt(%d) = %d, want %d", c.y, got, c.want)
		}
	}
}

func TestMenubarOverflowStep(t *testing.T) {
	mb := &Menubar{menus: make([]*menubarView, 4)}
	mb.hidden = []bool{false, true, true, false}
	mb.ovfOn = true
	// 可见槽: 0, 3, 4(省略号)
	cases := []struct {
		cur, dir, want int
	}{
		{0, 1, 3}, {3, 1, 4}, {4, 1, 0},
		{0, -1, 4}, {4, -1, 3}, {3, -1, 0},
	}
	for _, c := range cases {
		if got := mb.stepOpen(c.cur, c.dir); got != c.want {
			t.Fatalf("stepOpen(%d, %d) = %d, want %d", c.cur, c.dir, got, c.want)
		}
	}
	mb.ovfOn = false
	if got := mb.stepOpen(3, 1); got != 0 {
		t.Fatalf("无溢出时 stepOpen 应跳过省略号槽, got %d", got)
	}
}

func TestMirrorMenubarViewSharesItems(t *testing.T) {
	checkItem := &menuItem{id: 1, kind: menuKindCheck, text: "行号", checked: true}
	subItem := &menuItem{id: 2, kind: menuKindSub, text: "分享"}
	child := &menubarView{items: []*menuItem{checkItem}, subs: map[int32]*menubarView{}, nextID: 2}
	src := &menubarView{
		items:   []*menuItem{{id: 1, kind: menuKindNormal, text: "打开"}, subItem},
		subs:    map[int32]*menubarView{subItem.id: child},
		nextID:  3,
		radioCB: func(int32, string) {},
	}
	rootSub := &menuItem{id: 1, kind: menuKindSub, text: "文件"}
	mv := mirrorMenubarView(src, &Menubar{}, nil, rootSub)
	if len(mv.items) != 2 || mv.items[0] != src.items[0] || mv.items[1] != src.items[1] {
		t.Fatal("镜像视图应共享源菜单的 menuItem 指针")
	}
	mc := mv.subs[subItem.id]
	if mc == nil || mc.parent != mv || mc.parentItem != subItem {
		t.Fatal("镜像子视图的父子关系不对")
	}
	if len(mc.items) != 1 || mc.items[0] != checkItem {
		t.Fatal("嵌套子视图应共享源条目指针")
	}
	mc.items[0].checked = false
	if checkItem.checked {
		t.Fatal("共享条目状态改一边应同步")
	}
	if mv.radioCB == nil {
		t.Fatal("单选组回调应复制到镜像视图")
	}
}
