package opc

import (
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/beevik/etree"
)

func TestNumberingMaxima(t *testing.T) {
	root := NewXML("numbering").Root()
	check := func(a, n int) {
		t.Helper()
		gotA, gotN, err := NumberingMaxima(root)
		if err != nil || gotA != a || gotN != n {
			t.Fatalf("maxima = (%d,%d,%v), want (%d,%d)", gotA, gotN, err, a, n)
		}
	}
	check(-1, 0)
	root.CreateAttr("xmlns:x", "urn:other")
	root.CreateElement("x:num")
	root.CreateAttr("xmlns:alias", Word)
	for _, id := range []string{"17", "2"} {
		root.CreateElement("alias:abstractNum").CreateAttr("alias:abstractNumId", id)
	}
	root.CreateElement("w:num").CreateAttr("w:numId", "9")
	check(17, 9)
	for _, tag := range []string{"abstractNum", "num"} {
		e := root.CreateElement("w:" + tag)
		e.CreateAttr("w:"+tag+"Id", "invalid")
		if _, _, err := NumberingMaxima(root); err == nil {
			t.Fatalf("accepted invalid %s", tag)
		}
		root.RemoveChild(e)
	}
	root.CreateElement("w:num").CreateAttr("w:numId", strconv.Itoa(math.MaxInt))
	_, id, err := NumberingMaxima(root)
	if err != nil || NextID(&id) == nil || id != math.MaxInt {
		t.Fatal("exhausted instance ID wrapped or was ignored", id, err)
	}
}

func TestInsertNumberingPreservesPeersAndCleanup(t *testing.T) {
	for _, cleanup := range []bool{false, true} {
		root := NewXML("numbering").Root()
		root.CreateAttr("xmlns:x", "urn:other")
		foreign := root.CreateElement("x:num")
		root.CreateComment("preserved")
		want := []*etree.Element{foreign}
		var tail *etree.Element
		if cleanup {
			tail = root.CreateElement("w:numIdMacAtCleanup")
		}
		n1, n2 := etree.NewElement("w:num"), etree.NewElement("w:num")
		a1, a2 := etree.NewElement("w:abstractNum"), etree.NewElement("w:abstractNum")
		for _, e := range []*etree.Element{n1, a1, n2, a2} {
			InsertNumbering(root, e)
		}
		want = append(want, a1, a2, n1, n2)
		if cleanup {
			want = append(want, tail)
		}
		if !slices.Equal(root.ChildElements(), want) {
			t.Fatalf("wrong peer order with cleanup=%v", cleanup)
		}
	}
}
