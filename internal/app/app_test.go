package app

import (
	"reflect"
	"strings"
	"testing"
)

func TestTable(t *testing.T) {
	tb, err := ParseTable("Region;Amount\nNorth;1,000\nSouth;$250.50\nNorth;249.5\n;1")
	if err != nil {
		t.Fatal(err)
	}
	g := tb.GroupBy(0, 1)
	if len(g) != 3 || g[0].Key != "North" || g[0].Sum != 1249.5 || g[2].Key != "(empty)" {
		t.Errorf("%+v", g)
	}
	if !strings.Contains(tb.Describe(), "total 1501") {
		t.Error(tb.Describe())
	}
	for _, bad := range []string{"", "only,header"} {
		if _, err := ParseTable(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}

func TestPlanUsesNamedColumn(t *testing.T) {
	tb, _ := ParseTable("Month,Region,Units,Revenue\nJan,N,1,2\nFeb,S,3,4")
	p := plan("Report on Sales with Units by Region", "Sales", tb)
	if len(p) != 2 || p[1].Args["by"] != "Region" || p[1].Args["measure"] != "Units" {
		t.Errorf("%+v", p)
	}
}

func TestBlanks(t *testing.T) {
	if got := blanks("Compare {{a}} with {{ b c }} and {{a}}"); !reflect.DeepEqual(got, []string{"a", "b c"}) {
		t.Errorf("%v", got)
	}
}
