package ui

import "testing"

func TestMenuOptions(t *testing.T) {
	m := NewMenu()
	m.Item("复制", MenuShortcut("Ctrl+C"), MenuIcon("copy"), MenuInset())
	m.Label("人员", MenuInset())
	m.Sub("更多工具", func(s *Menu) {
		s.Item("刷新")
	}, MenuInset(), MenuIcon("wrench"))

	copyItem := m.byID[1]
	if copyItem.shortcut != "Ctrl+C" || copyItem.icon != "copy" || !copyItem.inset {
		t.Errorf("item opts not applied: %+v", copyItem)
	}
	label := m.byID[2]
	if label.kind != menuKindLabel || !label.disabled || !label.inset {
		t.Errorf("label opts: %+v", label)
	}
	sub := m.byID[3]
	if sub.kind != menuKindSub || !sub.inset || sub.icon != "wrench" {
		t.Errorf("sub opts: %+v", sub)
	}
	if child := m.byID[4]; child == nil || child.parent != sub.id {
		t.Errorf("sub child parent = %v, want %d", child, sub.id)
	}
}

func TestMenuDispatch(t *testing.T) {
	var gotCheck bool
	var selected bool
	m := NewMenu()
	m.Check("显示行号", true, MenuOnCheck(func(on bool) { gotCheck = on }))
	m.Radio("张伟", true, MenuGroup(1))
	m.Radio("李娜", false, MenuGroup(1))
	m.Item("删除", MenuOnSelect(func() { selected = true }))

	m.dispatch(1)
	if gotCheck || m.byID[1].checked {
		t.Errorf("check should toggle false: checked=%v cb=%v", m.byID[1].checked, gotCheck)
	}

	m.dispatch(3)
	if !m.byID[3].checked || m.byID[2].checked {
		t.Errorf("radio group not exclusive: zhang=%v li=%v", m.byID[2].checked, m.byID[3].checked)
	}

	m.dispatch(4)
	if !selected {
		t.Error("normal item onSelect not called")
	}
}

func TestMenuOnOpenChange(t *testing.T) {
	m := NewMenu()
	var got []bool
	m.OnOpenChange(func(open bool) { got = append(got, open) })
	m.notifyOpenChange(true)
	m.notifyOpenChange(false)
	if len(got) != 2 || !got[0] || got[1] {
		t.Fatalf("OnOpenChange 收到 %v, want [true false]", got)
	}
}

func TestMenuUnderDisabledSub(t *testing.T) {
	m := NewMenu()
	m.Sub("可用", func(s *Menu) { // 1
		s.Item("子项")                   // 2
		s.Sub("可用嵌套", func(ss *Menu) { // 3
			ss.Item("孙项") // 4
		})
	})
	m.Sub("禁用", func(s *Menu) { // 5
		s.Item("不可展开的子项")            // 6
		s.Separator()                // 7
		s.Sub("嵌套", func(ss *Menu) { // 8
			ss.Item("孙项") // 9
		})
	}, MenuDisabled())

	hidden := func(ids ...int32) {
		t.Helper()
		want := map[int32]bool{}
		for _, id := range ids {
			want[id] = true
		}
		for id := int32(1); id <= 9; id++ {
			if got := m.underDisabledSub(m.byID[id]); got != want[id] {
				t.Errorf("underDisabledSub(item %d=%q) = %v, want %v", id, m.byID[id].text, got, want[id])
			}
		}
	}
	// 禁用子菜单本身仍要显示(只是禁用态), 其后代(含分隔栏 / 嵌套子菜单的条目)不进原生菜单
	hidden(6, 7, 8, 9)

	// 整菜单禁用时, 所有子菜单的后代都不可展开, 顶层子菜单触发项本身仍保留
	m.SetDisabled(true)
	hidden(2, 3, 4, 6, 7, 8, 9)
}
