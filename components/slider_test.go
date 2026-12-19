package ui

import (
	"math"
	"testing"

	"github.com/twgh/xui"
)

// 这些测试只覆盖不依赖元素句柄的纯数值逻辑(值域换算 / 步进吸附 / 滑块间距)。
// 交互(拖拽、键盘)要靠探针程序验证。

func almost(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestSliderGeoFrac(t *testing.T) {
	s := &Slider{min: 0, max: 100, values: []float64{25}}
	if got := s.geoFrac(25); !almost(got, 0.25) {
		t.Fatalf("geoFrac(25) = %v, want 0.25", got)
	}
	if got := s.valueOfGeo(0.25); !almost(got, 25) {
		t.Fatalf("valueOfGeo(0.25) = %v, want 25", got)
	}
	s.inverted = true
	if got := s.geoFrac(25); !almost(got, 0.75) {
		t.Fatalf("inverted geoFrac(25) = %v, want 0.75", got)
	}
	if got := s.valueOfGeo(0.75); !almost(got, 25) {
		t.Fatalf("inverted valueOfGeo(0.75) = %v, want 25", got)
	}
	// 值域不是 0 起: 中间值仍映射到 0.5
	s2 := &Slider{min: 10, max: 20, values: []float64{15}}
	if got := s2.geoFrac(15); !almost(got, 0.5) {
		t.Fatalf("geoFrac(15) in [10,20] = %v, want 0.5", got)
	}
}

func TestSliderStepSnap(t *testing.T) {
	s := &Slider{min: 0, max: 100, step: 5, values: []float64{0}}
	s.setValueAt(0, 42)
	if !almost(s.values[0], 40) {
		t.Fatalf("step snap: got %v, want 40", s.values[0])
	}
	s.setValueAt(0, 101)
	if !almost(s.values[0], 100) {
		t.Fatalf("clamp max: got %v, want 100", s.values[0])
	}
	s.setValueAt(0, -3)
	if !almost(s.values[0], 0) {
		t.Fatalf("clamp min: got %v, want 0", s.values[0])
	}
}

func TestSliderValuesStayOrdered(t *testing.T) {
	// 双滑块: 左滑块不能越过右滑块(minStepsBetweenThumbs = 10)
	s := &Slider{min: 0, max: 100, step: 1, minSteps: 10, values: []float64{20, 60}}
	if !s.setValueAt(0, 55) {
		t.Fatal("setValueAt should change value")
	}
	if !almost(s.values[0], 50) || !almost(s.values[1], 60) {
		t.Fatalf("left thumb = %v / right = %v, want 50 / 60", s.values[0], s.values[1])
	}
	// 右滑块同理(试图压到左滑块上时停在 left+gap, 值不变)
	s.setValueAt(1, 10)
	if !almost(s.values[1], 60) {
		t.Fatalf("right thumb = %v, want 60 (left+gap)", s.values[1])
	}
}

func TestSliderNormalize(t *testing.T) {
	s := &Slider{min: 0, max: 100, values: []float64{80, 20, 150}}
	s.normalize()
	if len(s.values) != 3 {
		t.Fatalf("len = %d, want 3", len(s.values))
	}
	if !almost(s.values[0], 20) || !almost(s.values[1], 80) || !almost(s.values[2], 100) {
		t.Fatalf("normalize = %v, want [20 80 100]", s.values)
	}
}

func TestSliderMinGap(t *testing.T) {
	// 连续模式(step=0): 一格 = 值域千分之一
	s := &Slider{min: 0, max: 100}
	if got := s.unitStep(); !almost(got, 0.1) {
		t.Fatalf("continuous unit step = %v, want 0.1", got)
	}
	s.minSteps = 5
	if got := s.minGap(); !almost(got, 0.5) {
		t.Fatalf("min gap = %v, want 0.5", got)
	}
	// 有步进时按 step 计
	s2 := &Slider{min: 0, max: 100, step: 2, minSteps: 3}
	if got := s2.minGap(); !almost(got, 6) {
		t.Fatalf("step min gap = %v, want 6", got)
	}
}

func TestSliderEdgeAlignment(t *testing.T) {
	// 水平 200 宽: edge 时滑块**边缘**贴轨道端点(轨道端点 = 元素内缩 sliderHalo)
	start, length := sliderAxisSpan(200, false, true)
	if want := sliderHalo + sliderThumb/2; start != want {
		t.Fatalf("edge start = %d, want %d", start, want)
	}
	if want := 200 - 2*sliderHalo - sliderThumb; length != want {
		t.Fatalf("edge length = %d, want %d", length, want)
	}
	if got := start - sliderThumb/2; got != sliderHalo {
		t.Fatalf("f=0 时滑块左缘 = %d, want %d", got, sliderHalo)
	}
	if got := start + length + sliderThumb/2; got != 200-sliderHalo {
		t.Fatalf("f=1 时滑块右缘 = %d, want %d", got, 200-sliderHalo)
	}

	// center(旧语义): 中心贴轨道端点
	cs, cl := sliderAxisSpan(200, false, false)
	if cs != sliderHalo || cl != 200-2*sliderHalo {
		t.Fatalf("center span = (%d,%d), want (%d,%d)", cs, cl, sliderHalo, 200-2*sliderHalo)
	}

	// 垂直: 轴从底部起算, edge 同样内缩半个滑块
	vs, vl := sliderAxisSpan(200, true, true)
	if want := 200 - sliderHalo - sliderThumb/2; vs != want {
		t.Fatalf("vertical edge start = %d, want %d", vs, want)
	}
	if want := 200 - 2*sliderHalo - sliderThumb; vl != want {
		t.Fatalf("vertical edge length = %d, want %d", vl, want)
	}

	// 退化尺寸不产生负长度
	if _, l := sliderAxisSpan(4, false, true); l != 0 {
		t.Fatalf("过短元素 length = %d, want 0", l)
	}
}

func TestSliderLargeStep(t *testing.T) {
	// 未显式设置: 大步进 = step×10(旧行为); 连续模式为值域的一半
	s := &Slider{min: 0, max: 100, step: 2}
	if got := s.normalStep(); !almost(got, 2) {
		t.Fatalf("normalStep = %v, want 2", got)
	}
	if got := s.largeStepValue(); !almost(got, 20) {
		t.Fatalf("largeStepValue = %v, want 20", got)
	}
	c := &Slider{min: 0, max: 100}
	if got := c.largeStepValue(); !almost(got, 50) {
		t.Fatalf("连续模式 largeStepValue = %v, want 50", got)
	}
	// 显式 largeStep 优先
	e := &Slider{min: 0, max: 100, step: 1, largeStep: 7}
	if got := e.largeStepValue(); !almost(got, 7) {
		t.Fatalf("显式 largeStepValue = %v, want 7", got)
	}
}

func TestSliderValuesAccessors(t *testing.T) {
	s := &Slider{min: 0, max: 100, values: []float64{10, 90}}
	if got := s.Value(); !almost(got, 10) {
		t.Fatalf("Value = %v, want 10", got)
	}
	if got := s.ValueAt(1); !almost(got, 90) {
		t.Fatalf("ValueAt(1) = %v, want 90", got)
	}
	if got := s.ValueAt(5); !almost(got, 0) {
		t.Fatalf("ValueAt(out of range) = %v, want min", got)
	}
	vals := s.Values()
	vals[0] = 999
	if !almost(s.values[0], 10) {
		t.Fatal("Values() must return a copy")
	}
}

func TestSliderMarksNormalize(t *testing.T) {
	s := &Slider{min: 0, max: 100, marks: []SliderMark{
		{Value: 75, Label: "75"}, {Value: -5, Label: "越界"}, {Value: 25, Label: "25"},
		{Value: 75, Label: "重复"}, {Value: 125, Label: "越界2"},
	}}
	s.normalizeMarks()
	if len(s.marks) != 2 || !almost(s.marks[0].Value, 25) || !almost(s.marks[1].Value, 75) {
		t.Fatalf("normalizeMarks = %+v, want [25, 75]", s.marks)
	}
	if s.marks[1].Label != "75" {
		t.Fatalf("duplicate mark should keep the first, got %q", s.marks[1].Label)
	}
}

func TestSliderSnapMarks(t *testing.T) {
	s := &Slider{min: 0, max: 100, snapMarks: true, marks: []SliderMark{
		{Value: 0}, {Value: 25}, {Value: 50}, {Value: 75}, {Value: 100},
	}}
	cases := map[float64]float64{42: 50, 10: 0, 62: 50, 63: 75, 120: 100, -5: 0}
	for in, want := range cases {
		if got := s.snap(in); !almost(got, want) {
			t.Fatalf("snap(%v) = %v, want %v", in, got, want)
		}
	}
	// 候选值还受相邻滑块 / 间距夹出的边界约束
	if v, ok := s.nextSnapValue(44, 1, 0, 100); !ok || !almost(v, 50) {
		t.Fatalf("nextSnapValue up = (%v,%v), want 50", v, ok)
	}
	if _, ok := s.nextSnapValue(44, 1, 0, 45); ok {
		t.Fatal("nextSnapValue should respect upper bound")
	}
	if v, ok := s.nextSnapValue(50, -1, 0, 100); !ok || !almost(v, 25) {
		t.Fatalf("nextSnapValue down = (%v,%v), want 25", v, ok)
	}
	if v, ok := s.nextSnapValue(50, 1, 0, 100); !ok || !almost(v, 75) {
		t.Fatalf("nextSnapValue up = (%v,%v), want 75", v, ok)
	}
}

func TestSliderActiveInterval(t *testing.T) {
	s := &Slider{min: 0, max: 100, included: true, values: []float64{70}, hasStartPoint: true, startPoint: 50}
	f0, f1, ok := s.activeInterval()
	if !ok || !almost(f0, 0.5) || !almost(f1, 0.7) {
		t.Fatalf("startPoint interval = (%v,%v,%v), want (0.5,0.7,true)", f0, f1, ok)
	}
	s.inverted = true
	f0, f1, ok = s.activeInterval()
	if !ok || !almost(f0, 0.3) || !almost(f1, 0.5) {
		t.Fatalf("inverted interval = (%v,%v,%v), want (0.3,0.5,true)", f0, f1, ok)
	}
	s.inverted = false
	s.included = false
	if _, _, ok := s.activeInterval(); ok {
		t.Fatal("included=false must disable active interval")
	}
	s.included = true
	s.values = []float64{20, 80}
	s.hasStartPoint = true
	f0, f1, ok = s.activeInterval()
	if !ok || !almost(f0, 0.2) || !almost(f1, 0.8) {
		t.Fatalf("multi interval = (%v,%v,%v), want (0.2,0.8,true) ignoring startPoint", f0, f1, ok)
	}
}

func TestSliderDisabledThumbBoundary(t *testing.T) {
	s := &Slider{min: 0, max: 100, values: []float64{20, 50, 80}, disabledThumbs: []bool{false, true, false}}
	cases := map[float64]int{0: 0, 10: 0, 30: 0, 40: 0, 60: 2, 90: 2, 100: 2}
	for in, want := range cases {
		if got := s.nearestMovableThumb(in); got != want {
			t.Fatalf("nearestMovableThumb(%v) = %d, want %d", in, got, want)
		}
	}
	if s.movableActive() != 0 {
		t.Fatalf("movableActive = %d, want 0", s.movableActive())
	}
	s.active = 1
	if s.movableActive() == 1 {
		t.Fatal("movableActive must skip disabled thumb")
	}
	all := &Slider{min: 0, max: 100, values: []float64{20, 80}, disabledThumbs: []bool{true, true}}
	if got := all.nearestMovableThumb(50); got != -1 {
		t.Fatalf("all disabled nearestMovableThumb = %d, want -1", got)
	}
	if all.movableActive() != -1 {
		t.Fatalf("all disabled movableActive = %d, want -1", all.movableActive())
	}
}

func TestSliderEditableInsert(t *testing.T) {
	s := &Slider{min: 0, max: 100, step: 10, minSteps: 2, editable: true, maxCount: 3, values: []float64{20, 80}}
	if !s.effectiveEditable() {
		t.Fatal("editable should be effective without disabled thumbs")
	}
	if !s.tryInsertThumb(50) {
		t.Fatal("tryInsertThumb(50) should succeed")
	}
	if len(s.values) != 3 || !almost(s.values[0], 20) || !almost(s.values[1], 50) || !almost(s.values[2], 80) || s.active != 1 {
		t.Fatalf("after insert: values=%v active=%d", s.values, s.active)
	}
	if s.tryInsertThumb(35) {
		t.Fatal("tryInsertThumb must fail at maxCount")
	}

	// 间距不足 / 与已有值重合时拒绝
	s2 := &Slider{min: 0, max: 100, step: 10, minSteps: 2, editable: true, values: []float64{20, 80}}
	if s2.tryInsertThumb(20) {
		t.Fatal("duplicate value must be rejected")
	}
	if s2.tryInsertThumb(30) {
		t.Fatal("too close to neighbor must be rejected")
	}
	if !s2.tryInsertThumb(40) {
		t.Fatal("tryInsertThumb(40) should succeed at exact minGap boundary")
	}
	if !almost(s2.values[0], 20) || !almost(s2.values[1], 40) || !almost(s2.values[2], 80) {
		t.Fatalf("values after insert = %v, want [20 40 80]", s2.values)
	}

	// 存在禁用滑块时 editable 整体失效
	s2.disabledThumbs = []bool{false, true, false}
	if s2.effectiveEditable() {
		t.Fatal("editable must be disabled when any thumb is disabled")
	}
	if s2.tryInsertThumb(60) {
		t.Fatal("tryInsertThumb must fail when editable is disabled")
	}
	if s2.minKeepThumbs() != 1 {
		t.Fatalf("default minKeepThumbs = %d, want 1", s2.minKeepThumbs())
	}
	s3 := &Slider{editable: true, minCount: 3}
	if s3.minKeepThumbs() != 3 {
		t.Fatalf("minKeepThumbs = %d, want 3", s3.minKeepThumbs())
	}
}

func TestSliderDraggableTrackGate(t *testing.T) {
	s := &Slider{min: 0, max: 100, draggableTrack: true, values: []float64{20, 70}}
	if !s.effectiveDraggableTrack() {
		t.Fatal("range with draggableTrack should be effective")
	}
	s.editable = true
	if s.effectiveDraggableTrack() {
		t.Fatal("editable must take precedence over draggableTrack")
	}
	s.editable = false
	s.snapMarks = true
	s.marks = []SliderMark{{Value: 0}, {Value: 100}}
	if s.effectiveDraggableTrack() {
		t.Fatal("snapMarks must disable draggableTrack")
	}
	s.snapMarks = false
	s.disabledThumbs = []bool{false, true}
	if s.effectiveDraggableTrack() {
		t.Fatal("disabled thumb must disable draggableTrack")
	}
}

func TestSliderShiftRange(t *testing.T) {
	// step 对齐: 20 + 15 = 35 → 对齐到 40, 整体 +20
	got := sliderShiftRange([]float64{20, 50}, 15, 0, 100, 10)
	if !almost(got[0], 40) || !almost(got[1], 70) {
		t.Fatalf("shift +15 step10 = %v, want [40 70]", got)
	}
	// 起点夹在 min
	got = sliderShiftRange([]float64{20, 50}, -30, 0, 100, 10)
	if !almost(got[0], 0) || !almost(got[1], 30) {
		t.Fatalf("shift -30 = %v, want [0 30]", got)
	}
	// 终点夹在 max(跨度保持 30)
	got = sliderShiftRange([]float64{20, 50}, 100, 0, 100, 10)
	if !almost(got[0], 70) || !almost(got[1], 100) {
		t.Fatalf("shift +100 = %v, want [70 100]", got)
	}
	// 连续模式不对齐
	got = sliderShiftRange([]float64{20, 50}, 12.5, 0, 100, 0)
	if !almost(got[0], 32.5) || !almost(got[1], 62.5) {
		t.Fatalf("continuous shift = %v, want [32.5 62.5]", got)
	}
}

func TestSliderTooltipDesired(t *testing.T) {
	s := &Slider{min: 0, max: 100, values: []float64{10, 40, 80}, drag: -1}
	s.hoverThumb = 1
	if got := s.desiredTooltipThumbs(xui.State{}); len(got) != 1 || got[0] != 1 {
		t.Fatalf("auto hover desired = %v, want [1]", got)
	}
	s.drag = 2
	if got := s.desiredTooltipThumbs(xui.State{}); len(got) != 1 || got[0] != 2 {
		t.Fatalf("auto drag desired = %v, want [2]", got)
	}
	s.trackDrag = true
	if got := s.desiredTooltipThumbs(xui.State{}); len(got) != 0 {
		t.Fatalf("track drag desired = %v, want none", got)
	}
	s.trackDrag = false
	s.drag = -1
	s.tipOpenSet, s.tipOpen = true, true
	if got := s.desiredTooltipThumbs(xui.State{}); len(got) != 3 {
		t.Fatalf("open=true desired = %v, want all 3", got)
	}
	s.disabledThumbs = []bool{false, true, false}
	if got := s.desiredTooltipThumbs(xui.State{}); len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Fatalf("open=true with disabled thumb desired = %v, want [0 2]", got)
	}
	s.tipOpen = false
	if got := s.desiredTooltipThumbs(xui.State{}); len(got) != 0 {
		t.Fatalf("open=false desired = %v, want none", got)
	}
}
