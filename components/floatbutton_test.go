package ui

import (
	"testing"

	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xui"
)

// 组内条目的堆叠几何: 上下方向与触发钮右对齐、左右方向与触发钮底对齐,
// 第 i 个条目在触发钮外侧 i 个 (边长 + 间距) 处。
func TestFloatButtonPlacementRects(t *testing.T) {
	trig := floatButtonRect{x: 100, y: 100, w: 50, h: 50}
	items := []floatButtonRect{{w: 50, h: 50}, {w: 50, h: 50}}
	const gap int32 = 12

	top := floatButtonPlacementRects(trig, items, FloatButtonPlacementTop, gap)
	if top[0].x != 100 || top[0].y != 100-gap-50 {
		t.Errorf("top[0] = %+v, want x=100 y=%d", top[0], 100-gap-50)
	}
	if top[1].y != top[0].y-50-gap {
		t.Errorf("top[1].y = %d, want %d", top[1].y, top[0].y-50-gap)
	}

	bottom := floatButtonPlacementRects(trig, items, FloatButtonPlacementBottom, gap)
	if bottom[0].y != 100+50+gap || bottom[1].y != bottom[0].y+50+gap {
		t.Errorf("bottom = %+v", bottom)
	}

	left := floatButtonPlacementRects(trig, items, FloatButtonPlacementLeft, gap)
	if left[0].x != 100-gap-50 || left[0].y != 100+50-50 {
		t.Errorf("left[0] = %+v, want x=%d y=100", left[0], 100-gap-50)
	}
	if left[1].x != left[0].x-50-gap {
		t.Errorf("left[1].x = %d, want %d", left[1].x, left[0].x-50-gap)
	}

	right := floatButtonPlacementRects(trig, items, FloatButtonPlacementRight, gap)
	if right[0].x != 100+50+gap || right[1].x != right[0].x+50+gap {
		t.Errorf("right = %+v", right)
	}
}

// 虚线节拍: [dash, gap] 交替, 段数向上取整后按总长均分步长(首尾不留碎点)。
func TestButtonDashIntervals(t *testing.T) {
	got := buttonDashIntervals(10, 4, 3)
	// ceil(10/7) = 2 段, 步长均分 5 → [0,4] [5,9], 末尾留 1px 空隙
	want := [][2]float32{{0, 4}, {5, 9}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if buttonDashIntervals(0, 4, 3) != nil || buttonDashIntervals(10, 0, 3) != nil {
		t.Errorf("零长度/零实线段应返回 nil")
	}
}

// 圆角轮廓采样: 正圆时四角半径被夹到短边一半, 采样点全部落在矩形内,
// 且首尾闭合(最后一点回到起点附近)。
func TestButtonRoundRectPoints(t *testing.T) {
	rc := xc.RECT{Left: 0, Top: 0, Right: 40, Bottom: 40}
	pts := buttonRoundRectPoints(rc, xui.UniformCorners(20))
	if len(pts) < 100 {
		t.Fatalf("采样点太少: %d", len(pts))
	}
	for _, p := range pts {
		if p.x < -0.01 || p.x > 40.01 || p.y < -0.01 || p.y > 40.01 {
			t.Fatalf("采样点越界: %+v", p)
		}
	}
	first, last := pts[0], pts[len(pts)-1]
	if absF(first.x-last.x) > 0.6 || absF(first.y-last.y) > 0.6 {
		t.Errorf("轮廓没有闭合: first=%+v last=%+v", first, last)
	}
	// 正圆的采样点都应落在半径 20 的圆上(允许采样误差)。
	for _, p := range pts {
		dx, dy := float64(p.x-20), float64(p.y-20)
		if d := dx*dx + dy*dy; d < 19.0*19.0 || d > 21.0*21.0 {
			t.Fatalf("正圆采样点不在圆上: %+v", p)
		}
	}
}

func absF(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
