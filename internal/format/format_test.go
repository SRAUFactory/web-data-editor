package format

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseCSV_Basic(t *testing.T) {
	input := "a,b,c\n1,2,3"
	got, err := ParseCSV(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := [][]string{{"a", "b", "c"}, {"1", "2", "3"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("got %v, want %v", got, expected)
	}
}

func TestParseCSV_MultilineCells(t *testing.T) {
	// Cell containing internal newline
	input := "\"col1\",\"col\n2\",\"col3\"\n\"val\n1\",\"val2\",\"val3\""
	got, err := ParseCSV(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := [][]string{
		{"col1", "col\n2", "col3"},
		{"val\n1", "val2", "val3"},
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("got %v, want %v", got, expected)
	}
}

func TestParse_JaggedRowsNormalized(t *testing.T) {
	tests := []struct {
		name     string
		fileType FileType
		input    string
		want     [][]string
	}{
		{
			name:     "CSV shorter second row",
			fileType: TypeCSV,
			input:    "a,b,c\nd,e\n",
			want:     [][]string{{"a", "b", "c"}, {"d", "e", ""}},
		},
		{
			name:     "CSV longer second row",
			fileType: TypeCSV,
			input:    "a,b\nc,d,e\n",
			want:     [][]string{{"a", "b", ""}, {"c", "d", "e"}},
		},
		{
			name:     "TSV shorter second row",
			fileType: TypeTSV,
			input:    "a\tb\tc\nd\te",
			want:     [][]string{{"a", "b", "c"}, {"d", "e", ""}},
		},
		{
			name:     "JSON jagged array of arrays",
			fileType: TypeJSON,
			input:    `[["a", "b"], ["c", "d", "e"]]`,
			want:     [][]string{{"a", "b", ""}, {"c", "d", "e"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseData(tt.input, tt.fileType)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseTSV(t *testing.T) {
	input := "a\tb\tc\n1\t2\t3"
	got, err := ParseTSV(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := [][]string{{"a", "b", "c"}, {"1", "2", "3"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("got %v, want %v", got, expected)
	}
}

func TestParseJSON(t *testing.T) {
	t.Run("Array of Arrays", func(t *testing.T) {
		input := `[["a", "b"], ["1", 2]]`
		got, err := ParseJSON(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := [][]string{{"a", "b"}, {"1", "2"}}
		if !reflect.DeepEqual(got, expected) {
			t.Errorf("got %v, want %v", got, expected)
		}
	})

	t.Run("Array of Objects", func(t *testing.T) {
		input := `[{"col1": "val1", "col2": "val2"}, {"col1": "val3", "col2": "val4"}]`
		got, err := ParseJSON(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := [][]string{
			{"col1", "col2"},
			{"val1", "val2"},
			{"val3", "val4"},
		}
		if !reflect.DeepEqual(got, expected) {
			t.Errorf("got %v, want %v", got, expected)
		}
	})

	t.Run("Array of Objects preserves key appearance order and header row", func(t *testing.T) {
		input := `[{"e":"5","b":"2","d":"4","a":"1","c":"3"},{"c":"30","f":"60","a":"10"}]`
		expected := [][]string{
			{"e", "b", "d", "a", "c", "f"},
			{"5", "2", "4", "1", "3", ""},
			{"", "", "", "10", "30", "60"},
		}
		for i := 0; i < 50; i++ {
			got, err := ParseJSON(input)
			if err != nil {
				t.Fatalf("iteration %d: unexpected error: %v", i, err)
			}
			if !reflect.DeepEqual(got, expected) {
				t.Fatalf("iteration %d: got %v, want %v", i, got, expected)
			}
		}
	})

	t.Run("Array of Scalars", func(t *testing.T) {
		input := `["a", "b", "c"]`
		got, err := ParseJSON(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := [][]string{{"a"}, {"b"}, {"c"}}
		if !reflect.DeepEqual(got, expected) {
			t.Errorf("got %v, want %v", got, expected)
		}
	})

	t.Run("Scalar", func(t *testing.T) {
		input := `"single"`
		got, err := ParseJSON(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := [][]string{{"single"}}
		if !reflect.DeepEqual(got, expected) {
			t.Errorf("got %v, want %v", got, expected)
		}
	})

	t.Run("Array of Objects with mixed array element preserves subsequent rows", func(t *testing.T) {
		input := `[{"a":1},[10,20],{"a":3}]`
		expected := [][]string{
			{"a"},
			{"1"},
			{""},
			{"3"},
		}
		got, err := ParseJSON(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reflect.DeepEqual(got, expected) {
			t.Errorf("got %v, want %v", got, expected)
		}
	})

	t.Run("Nested object and array values are JSON strings without HTML escaping", func(t *testing.T) {
		input := `[{"x":{"z":"<b>&","a":1},"y":[1,2]}]`
		got, err := ParseJSON(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := [][]string{
			{"x", "y"},
			{`{"a":1,"z":"<b>&"}`, `[1,2]`},
		}
		if !reflect.DeepEqual(got, expected) {
			t.Errorf("got %v, want %v", got, expected)
		}
	})

	t.Run("Trailing garbage returns error", func(t *testing.T) {
		if _, err := ParseJSON(`[["a"]] xyz`); err == nil {
			t.Fatalf("expected error for trailing data, got nil")
		}
	})
}

func TestSerializeCSV_SingleEmptyColumnRoundtrip(t *testing.T) {
	tests := []struct {
		name string
		rows [][]string
	}{
		{
			name: "all empty 3x1",
			rows: [][]string{{""}, {""}, {""}},
		},
		{
			name: "empty middle row in 1 col",
			rows: [][]string{{"h"}, {""}, {"x"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := SerializeCSV(tt.rows, LF)
			if err != nil {
				t.Fatalf("SerializeCSV error: %v", err)
			}
			got, err := ParseCSV(out)
			if err != nil {
				t.Fatalf("ParseCSV error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.rows) {
				t.Errorf("roundtrip failed: got %q (from %q), want %q", got, out, tt.rows)
			}
		})
	}
}

func TestSerializeCSV(t *testing.T) {
	rows := [][]string{
		{"a", "b,c", "d\ne"},
		{"1", "2", "3"},
	}

	t.Run("LF", func(t *testing.T) {
		out, err := SerializeCSV(rows, LF)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(out, "\"b,c\"") {
			t.Errorf("expected quoted comma, got: %q", out)
		}
		// verify roundtrip
		parsed, err := ParseCSV(out)
		if err != nil {
			t.Fatalf("parse error on roundtrip: %v", err)
		}
		if !reflect.DeepEqual(parsed, rows) {
			t.Errorf("roundtrip failed: got %v, want %v", parsed, rows)
		}
	})

	t.Run("CRLF", func(t *testing.T) {
		out, err := SerializeCSV(rows, CRLF)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(out, "\r\n") {
			t.Errorf("expected CRLF line endings, got: %q", out)
		}
	})
	t.Run("trailing newline for all line endings", func(t *testing.T) {
		simple := [][]string{{"a", "b"}, {"c", "d"}}
		for _, tc := range []struct {
			le   LineEnding
			want string
		}{
			{LF, "a,b\nc,d\n"},
			{CRLF, "a,b\r\nc,d\r\n"},
			{CR, "a,b\rc,d\r"},
		} {
			out, err := SerializeCSV(simple, tc.le)
			if err != nil {
				t.Fatalf("SerializeCSV(%s) error: %v", tc.le, err)
			}
			if out != tc.want {
				t.Errorf("SerializeCSV(%s) = %q, want %q", tc.le, out, tc.want)
			}
		}
	})
}

func TestSerializeTSV(t *testing.T) {
	t.Run("basic and trailing newline for all line endings", func(t *testing.T) {
		rows := [][]string{{"a", "b"}, {"c", "d"}}
		for _, tc := range []struct {
			le   LineEnding
			want string
		}{
			{LF, "a\tb\nc\td\n"},
			{CRLF, "a\tb\r\nc\td\r\n"},
			{CR, "a\tb\rc\td\r"},
		} {
			out, err := SerializeTSV(rows, tc.le)
			if err != nil {
				t.Fatalf("SerializeTSV(%s) unexpected error: %v", tc.le, err)
			}
			if out != tc.want {
				t.Errorf("SerializeTSV(%s) = %q, want %q", tc.le, out, tc.want)
			}
		}
	})

	t.Run("roundtrip with tab newline and quotes", func(t *testing.T) {
		rows := [][]string{
			{`"x" y`, "a\tb"},
			{"multi\nline", "z"},
		}
		for _, le := range []LineEnding{LF, CRLF, CR} {
			t.Run(string(le), func(t *testing.T) {
				out, err := SerializeTSV(rows, le)
				if err != nil {
					t.Fatalf("SerializeTSV error: %v", err)
				}
				parsed, err := ParseTSV(out)
				if err != nil {
					t.Fatalf("ParseTSV error: %v", err)
				}
				if !reflect.DeepEqual(parsed, rows) {
					t.Errorf("roundtrip failed for %s: got %q, want %q", le, parsed, rows)
				}
			})
		}
	})
}

func TestSerializeMarkdown(t *testing.T) {
	rows := [][]string{
		{"Header 1", "Header | 2"},
		{"Val 1", "Val\n2"},
	}
	out, err := SerializeMarkdown(rows, LF)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "| Header 1 | Header \\| 2 |\n| --- | --- |\n| Val 1 | Val 2 |"
	if out != expected {
		t.Errorf("got %q, want %q", out, expected)
	}
}

func TestTestdataFixtures(t *testing.T) {
	dir := "../../testdata"
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("failed to read testdata dir: %v", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		contentBytes, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("failed to read %s: %v", entry.Name(), err)
		}
		content := string(contentBytes)

		t.Run(entry.Name(), func(t *testing.T) {
			if strings.HasSuffix(entry.Name(), ".csv") {
				records, err := ParseCSV(content)
				if err != nil {
					t.Fatalf("ParseCSV failed on fixture %s: %v", entry.Name(), err)
				}
				if len(records) == 0 {
					t.Fatalf("expected non-empty records for %s", entry.Name())
				}
			} else if strings.HasSuffix(entry.Name(), ".tsv") {
				records, err := ParseTSV(content)
				if err != nil {
					t.Fatalf("ParseTSV failed on fixture %s: %v", entry.Name(), err)
				}
				if len(records) == 0 {
					t.Fatalf("expected non-empty records for %s", entry.Name())
				}
			}
		})
	}
}

func FuzzCSVParser(f *testing.F) {
	// Seed corpus
	f.Add("a,b,c\n1,2,3")
	f.Add("\"hello\nworld\",test,123")
	f.Add("<html lang=\"jp\">,</html>,<script/>")
	f.Add("a\r\nb\r\nc")
	f.Add("a\rb\rc")

	f.Fuzz(func(t *testing.T, input string) {
		records, err := ParseCSV(input)
		if err != nil {
			// Parsing error on arbitrary input is acceptable
			return
		}
		// If parse succeeded, re-serializing should not crash
		out, err := SerializeCSV(records, LF)
		if err != nil {
			t.Fatalf("SerializeCSV failed after valid parse: %v", err)
		}
		// Roundtrip parse
		_, err = ParseCSV(out)
		if err != nil {
			t.Fatalf("ParseCSV failed on serialized output: %v", err)
		}
	})
}
