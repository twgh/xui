package ui

import (
	"reflect"
	"testing"
	"time"
)

func TestNormalizePopoverTriggers(t *testing.T) {
	click := []PopoverTrigger{PopoverTriggerClick}
	cases := []struct {
		name string
		in   []PopoverTrigger
		want []PopoverTrigger
	}{
		{"nil 回落 Click", nil, click},
		{"空列表回落 Click", []PopoverTrigger{}, click},
		{"默认 Click", []PopoverTrigger{PopoverTriggerClick}, click},
		{"多触发组合保序", []PopoverTrigger{PopoverTriggerHover, PopoverTriggerClick}, []PopoverTrigger{PopoverTriggerHover, PopoverTriggerClick}},
		{"去重", []PopoverTrigger{PopoverTriggerHover, PopoverTriggerHover, PopoverTriggerFocus}, []PopoverTrigger{PopoverTriggerHover, PopoverTriggerFocus}},
		{"非法值忽略", []PopoverTrigger{PopoverTrigger(99), PopoverTrigger(-1)}, click},
		{"非法值夹在中间", []PopoverTrigger{PopoverTriggerContextMenu, PopoverTrigger(7), PopoverTriggerFocus}, []PopoverTrigger{PopoverTriggerContextMenu, PopoverTriggerFocus}},
	}
	for _, c := range cases {
		got := normalizePopoverTriggers(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: normalizePopoverTriggers(%v) = %v, want %v", c.name, c.in, got, c.want)
		}
	}
}

func TestPopoverTriggerOptions(t *testing.T) {
	p := &Popover{}
	WithPopoverTrigger(PopoverTriggerHover, PopoverTriggerContextMenu, PopoverTriggerHover)(p)
	if !p.hasTrigger(PopoverTriggerHover) || !p.hasTrigger(PopoverTriggerContextMenu) {
		t.Fatalf("triggers = %v, want Hover + ContextMenu", p.triggers)
	}
	if p.hasTrigger(PopoverTriggerClick) || p.hasTrigger(PopoverTriggerFocus) {
		t.Fatalf("triggers = %v, 不应包含 Click / Focus", p.triggers)
	}

	p2 := &Popover{}
	WithPopoverTrigger()(p2)
	if !p2.hasTrigger(PopoverTriggerClick) || len(p2.triggers) != 1 {
		t.Fatalf("空触发器应回落到 Click, got %v", p2.triggers)
	}

	p3 := &Popover{mouseEnterDelay: popoverHoverEnterDelay, mouseLeaveDelay: popoverHoverLeaveDelay}
	WithPopoverMouseEnterDelay(250 * time.Millisecond)(p3)
	WithPopoverMouseLeaveDelay(0)(p3)
	if p3.mouseEnterDelay != 250*time.Millisecond || p3.mouseLeaveDelay != 0 {
		t.Fatalf("delays = %v / %v", p3.mouseEnterDelay, p3.mouseLeaveDelay)
	}
	WithPopoverMouseEnterDelay(-1 * time.Second)(p3)
	if p3.mouseEnterDelay != 250*time.Millisecond {
		t.Fatalf("负延时不应覆盖, got %v", p3.mouseEnterDelay)
	}

	p4 := &Popover{}
	WithPopoverDestroyOnHide()(p4)
	if !p4.destroyOnHide {
		t.Fatal("destroyOnHide 未置位")
	}

	// 调用方切片被后续改动不应影响选项捕获的快照
	in := []PopoverTrigger{PopoverTriggerHover}
	p5 := &Popover{}
	WithPopoverTrigger(in...)(p5)
	in[0] = PopoverTriggerFocus
	if !p5.hasTrigger(PopoverTriggerHover) || p5.hasTrigger(PopoverTriggerFocus) {
		t.Fatalf("触发器快照被外部切片改动: %v", p5.triggers)
	}
}
