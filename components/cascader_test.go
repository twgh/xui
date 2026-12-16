package ui

import "testing"

func cascaderTestNodes() []*CascaderNode {
	return []*CascaderNode{
		{Value: "zj", Text: "浙江", Children: []*CascaderNode{
			{Value: "hz", Text: "杭州", Children: []*CascaderNode{
				{Value: "xh", Text: "西湖"},
				{Value: "yh", Text: "余杭", Disabled: true},
			}},
			{Value: "nb", Text: "宁波", Children: []*CascaderNode{
				{Value: "hs", Text: "海曙"},
			}},
		}},
		{Value: "js", Text: "Jiangsu", Children: []*CascaderNode{
			{Value: "nj", Text: "Nanjing", Children: []*CascaderNode{
				{Value: "gl", Text: "Gulou"},
			}},
		}},
	}
}

func TestCascaderLabel(t *testing.T) {
	if got := cascaderLabel(&CascaderNode{Value: "v"}); got != "v" {
		t.Fatalf("Text 为空时应回落 Value, got %q", got)
	}
	if got := cascaderLabel(&CascaderNode{Value: "v", Text: "文字"}); got != "文字" {
		t.Fatalf("应优先 Text, got %q", got)
	}
	if got := cascaderLabel(nil); got != "" {
		t.Fatalf("nil 应返回空, got %q", got)
	}
}

func TestCascaderResolve(t *testing.T) {
	nodes := cascaderTestNodes()
	path := cascaderResolve(nodes, []string{"zj", "hz", "xh"})
	if len(path) != 3 || path[0].Value != "zj" || path[2].Value != "xh" {
		t.Fatalf("合法路径应逐层解析, got %+v", path)
	}
	if got := cascaderResolve(nodes, []string{"zj", "hz", "nope"}); got != nil {
		t.Fatalf("任一层匹配不上应返回 nil, got %+v", got)
	}
	if got := cascaderResolve(nodes, nil); got != nil {
		t.Fatalf("空路径应返回 nil, got %+v", got)
	}
	if got := cascaderPathValues(path); len(got) != 3 || got[0] != "zj" || got[2] != "xh" {
		t.Fatalf("路径转值不对: %+v", got)
	}
}

func TestCascaderSearch(t *testing.T) {
	nodes := cascaderTestNodes()

	got := cascaderSearch(nodes, "杭州", 50, false)
	if len(got) != 2 {
		t.Fatalf("匹配父级应返回其下叶子, got %d", len(got))
	}
	if got[0][len(got[0])-1].Value != "xh" || got[1][len(got[1])-1].Value != "yh" {
		t.Fatalf("搜索结果顺序不对: %+v", got)
	}

	got = cascaderSearch(nodes, "浙江", 50, false)
	if len(got) != 3 {
		t.Fatalf("匹配顶层应返回全部叶子, got %d", len(got))
	}

	got = cascaderSearch(nodes, "jiangsu", 50, false)
	if len(got) != 1 || got[0][2].Value != "gl" {
		t.Fatalf("应不区分大小写匹配完整路径, got %+v", got)
	}

	got = cascaderSearch(nodes, "浙江", 2, false)
	if len(got) != 2 {
		t.Fatalf("limit 应生效, got %d", len(got))
	}

	got = cascaderSearch(nodes, "杭州", 50, true)
	if len(got) != 3 || got[0][len(got[0])-1].Value != "hz" {
		t.Fatalf("changeOnSelect 时应额外包含自身匹配的父项, got %+v", got)
	}

	if got := cascaderSearch(nodes, "  ", 50, false); got != nil {
		t.Fatalf("空搜索词应返回 nil, got %+v", got)
	}
	if got := cascaderSearch(nodes, "不存在", 50, false); len(got) != 0 {
		t.Fatalf("无匹配应返回空, got %+v", got)
	}
}
