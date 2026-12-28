package tabledata

import (
	"reflect"
	"strings"
	"testing"
)

func TestThousandsGrouping(t *testing.T) {
	d := Data{Headers: []string{"N"}, Rows: [][]string{{"1,234.5"}, {"-12,000"}, {"999"}}}
	got, err := d.Sort(SortKey{Kind: Number})
	if err != nil || got.Rows[0][0] != "-12,000" || got.Rows[2][0] != "1,234.5" {
		t.Fatal(got, err)
	}
	for _, v := range []string{"1,2,3", "1,,000", "2,", "1.2,000", "12,34"} {
		d.Rows[0][0] = v
		if _, err := d.Sort(SortKey{Kind: Number}); err == nil {
			t.Fatal(v)
		}
	}
}
func TestExactStableSortAndMissing(t *testing.T) {
	input := Data{Headers: []string{"value", "identity"}, Rows: [][]string{{"9007199254740993", "b"}, {"9007199254740992", "a"}, {"", "unknown"}, {"9007199254740993", "c"}}}
	got, err := input.Sort(SortKey{Column: 0, Kind: Number, Descending: true})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"9007199254740993", "b"}, {"9007199254740993", "c"}, {"9007199254740992", "a"}, {"", "unknown"}}
	if !reflect.DeepEqual(got.Rows, want) {
		t.Fatalf("%v", got.Rows)
	}
	got.Rows[0][0] = "changed"
	if input.Rows[0][0] != "9007199254740993" {
		t.Fatal("source changed")
	}
	if _, err := (Data{Headers: []string{"x"}, Rows: [][]string{{"unknown"}}}).Sort(SortKey{Kind: Number}); err == nil {
		t.Fatal("invented numeric value")
	}
}
func TestWidthsFitEveryColumn(t *testing.T) {
	budget, err := AvailableWidth(11906, 1077, 1077, 0, 400, 9746)
	if err != nil {
		t.Fatal(err)
	}
	widths, err := Widths(budget, []string{"4.23cm", "3.44cm", "3.44cm", "3.44cm", "3.44cm"})
	if err != nil {
		t.Fatal(err)
	}
	sum := 0
	for _, w := range widths {
		if w <= 0 {
			t.Fatal(widths)
		}
		sum += w
	}
	if sum != budget {
		t.Fatal(widths, budget)
	}
	exact, err := Widths(8000, []string{"1in", "20%", ""})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(exact, []int{1440, 1600, 4960}) {
		t.Fatal(exact)
	}
	for _, bad := range []string{"-2cm", "NaN", "1e99999pt", "0%"} {
		if _, err := Widths(8000, []string{bad}); err == nil {
			t.Fatal(bad)
		}
	}
}
func TestTransformsAndExplicitFormats(t *testing.T) {
	d := Data{Headers: []string{"key", "value"}, Rows: [][]string{{"one", "9007199254740993"}, {"two", "null"}}}
	selected, err := d.Select([]int{1, 0})
	if err != nil {
		t.Fatal(err)
	}
	if selected.Rows[0][0] != "9007199254740993" {
		t.Fatal(selected)
	}
	if _, err := d.Select([]int{0, 0}); err == nil {
		t.Fatal("duplicate admitted")
	}
	transposed, err := d.Transpose()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(transposed.Headers, []string{"key", "one", "two"}) {
		t.Fatal(transposed)
	}
	display, full, err := Shorten("分区_very_long_suffix_末尾", 12)
	if err != nil || len([]rune(display)) != 12 || !strings.HasSuffix(display, "_末尾") || full != "分区_very_long_suffix_末尾" {
		t.Fatal(display, full, err)
	}
	formatted, err := Value("9007199254740993", Format{Mode: "decimal", Digits: 2})
	if err != nil || formatted != "9007199254740993.00" {
		t.Fatal(formatted, err)
	}
	bytes, err := Value("1.5", Format{Mode: "bytes_mb", Digits: 1})
	if err != nil || bytes != "1.5 MiB" {
		t.Fatal(bytes, err)
	}
	if _, err := Value("unknown", Format{Mode: "decimal"}); err == nil {
		t.Fatal("unknown formatted as zero")
	}
}

func TestNumericExpansionIsBoundedBeforeAllocation(t *testing.T) {
	for _, text := range []string{"1e1000000000", "1e-1000000000", strings.Repeat("9", 4097)} {
		if _, err := Value(text, Format{Mode: "decimal"}); err == nil {
			t.Fatal("unbounded format accepted")
		}
		if _, err := Widths(8000, []string{text + "pt"}); err == nil {
			t.Fatal("unbounded width accepted")
		}
		if _, err := (Data{Headers: []string{"Number"}, Rows: [][]string{{text}}}).Sort(SortKey{Kind: Number}); err == nil {
			t.Fatal("unbounded sort accepted")
		}
	}
}

func TestTransformResultsOwnHeadersRowsAndCells(t *testing.T) {
	original := Data{Headers: []string{"Key", "Value"}, Rows: [][]string{{"b", "2"}, {"a", "1"}}}
	for _, tc := range []struct {
		name      string
		transform func(Data) (Data, error)
		want      Data
	}{
		{"select", func(d Data) (Data, error) { return d.Select([]int{1, 0}) }, Data{Headers: []string{"Value", "Key"}, Rows: [][]string{{"2", "b"}, {"1", "a"}}}},
		{"transpose", func(d Data) (Data, error) { return d.Transpose() }, Data{Headers: []string{"Key", "b", "a"}, Rows: [][]string{{"Value", "2", "1"}}}},
		{"sort", func(d Data) (Data, error) { return d.Sort(SortKey{Column: 0}) }, Data{Headers: []string{"Key", "Value"}, Rows: [][]string{{"a", "1"}, {"b", "2"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input, err := original.Clone()
			if err != nil {
				t.Fatal(err)
			}
			result, err := tc.transform(input)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(result, tc.want) {
				t.Fatal("transformed values", result)
			}
			for i := range input.Headers {
				input.Headers[i] = "input"
			}
			for _, row := range input.Rows {
				for i := range row {
					row[i] = "input"
				}
			}
			if !reflect.DeepEqual(result, tc.want) {
				t.Fatal("input aliases transformed values", result)
			}
			for i := range result.Headers {
				result.Headers[i] = "result"
			}
			for _, row := range result.Rows {
				for i := range row {
					row[i] = "result"
				}
			}
			if !reflect.DeepEqual(input, Data{Headers: []string{"input", "input"}, Rows: [][]string{{"input", "input"}, {"input", "input"}}}) {
				t.Fatal("result aliases input", input)
			}
		})
	}
}
func TestTransformsPreserveEmptyShapeAndRejectRaggedInput(t *testing.T) {
	for _, rows := range [][][]string{nil, {}} {
		d := Data{Headers: []string{"A"}, Rows: rows}
		sorted, err := d.Sort()
		if err != nil || sorted.Rows == nil || len(sorted.Rows) != 0 {
			t.Fatal("sort empty shape", sorted, err)
		}
		selected, err := d.Select([]int{0})
		if err != nil || selected.Rows == nil || len(selected.Rows) != 0 {
			t.Fatal("select empty shape", selected, err)
		}
		transposed, err := d.Transpose()
		if err != nil || transposed.Rows == nil || len(transposed.Rows) != 0 || !reflect.DeepEqual(transposed.Headers, []string{"A"}) {
			t.Fatal("transpose empty shape", transposed, err)
		}
	}
	bad := Data{Headers: []string{"A", "B"}, Rows: [][]string{{"one"}}}
	if _, err := bad.Select([]int{0}); err == nil {
		t.Fatal("select accepted ragged input")
	}
	if _, err := bad.Transpose(); err == nil {
		t.Fatal("transpose accepted ragged input")
	}
	if _, err := bad.Sort(); err == nil {
		t.Fatal("sort accepted ragged input")
	}
}
