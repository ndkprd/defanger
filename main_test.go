package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitlab.com/endekasoft/defanger/internal/defang"
)

// ── readFrom ──────────────────────────────────────────────────────────────────

func TestReadFrom_Happy(t *testing.T) {
	input := "1.1.1.1\n# comment\n\nhttps://example.com\n"
	got, err := readFrom(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"1.1.1.1", "https://example.com"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d; got %v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("[%d] = %q, want %q", i, got[i], w)
		}
	}
}

func TestReadFrom_Empty(t *testing.T) {
	got, err := readFrom(strings.NewReader(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}

// ── readLines happy paths ─────────────────────────────────────────────────────

func TestReadLines_Happy(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name:    "normal entries",
			content: "1.1.1.1\nhttps://example.com\n8.8.8.8\n",
			want:    []string{"1.1.1.1", "https://example.com", "8.8.8.8"},
		},
		{
			name:    "comments skipped",
			content: "# this is a comment\n1.1.1.1\n# another comment\n8.8.8.8\n",
			want:    []string{"1.1.1.1", "8.8.8.8"},
		},
		{
			name:    "blank lines skipped",
			content: "\n1.1.1.1\n\n\nhttps://example.com\n\n",
			want:    []string{"1.1.1.1", "https://example.com"},
		},
		{
			name:    "leading and trailing spaces trimmed",
			content: "  1.1.1.1  \n  https://example.com  \n",
			want:    []string{"1.1.1.1", "https://example.com"},
		},
		{
			name:    "windows line endings",
			content: "1.1.1.1\r\nhttps://example.com\r\n8.8.8.8\r\n",
			want:    []string{"1.1.1.1", "https://example.com", "8.8.8.8"},
		},
		{
			name:    "mixed comments blanks and entries",
			content: "# header\n\n1.1.1.1\n# mid\n\nhttps://example.com\n",
			want:    []string{"1.1.1.1", "https://example.com"},
		},
		{
			name:    "inline hash not a comment",
			content: "https://example.com/path#fragment\n",
			want:    []string{"https://example.com/path#fragment"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := writeTempFile(t, tc.content)
			got, err := readLines(f)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("len = %d, want %d; got %v", len(got), len(tc.want), got)
			}
			for i, w := range tc.want {
				if got[i] != w {
					t.Errorf("[%d] = %q, want %q", i, got[i], w)
				}
			}
		})
	}
}

// ── readLines unhappy paths ───────────────────────────────────────────────────

func TestReadLines_FileNotFound(t *testing.T) {
	_, err := readLines("/nonexistent/path/that/does/not/exist.txt")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestReadLines_EmptyFile(t *testing.T) {
	f := writeTempFile(t, "")
	got, err := readLines(f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want empty slice", got)
	}
}

func TestReadLines_OnlyComments(t *testing.T) {
	f := writeTempFile(t, "# comment one\n# comment two\n")
	got, err := readLines(f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want empty slice", got)
	}
}

func TestReadLines_OnlyBlanks(t *testing.T) {
	f := writeTempFile(t, "\n\n\n   \n\t\n")
	got, err := readLines(f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want empty slice", got)
	}
}

func TestReadLines_IsDirectory(t *testing.T) {
	dir := t.TempDir()
	_, err := readLines(dir)
	if err == nil {
		t.Fatal("expected error when path is a directory, got nil")
	}
}

// ── writeOutput happy paths ───────────────────────────────────────────────────

var sampleResults = []defang.Result{
	{Input: "1.1.1.1", Defanged: "1[.]1[.]1[.]1", Type: "ip"},
	{Input: "https://evil.example.com", Defanged: "hxxps://evil[.]example[.]com", Type: "url"},
}

func TestWriteOutput_PlainToFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.txt")
	if err := writeOutput(sampleResults, "plain", out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, _ := os.ReadFile(out)
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %v", len(lines), lines)
	}
	if lines[0] != "1[.]1[.]1[.]1" {
		t.Errorf("line 0 = %q, want %q", lines[0], "1[.]1[.]1[.]1")
	}
	if lines[1] != "hxxps://evil[.]example[.]com" {
		t.Errorf("line 1 = %q, want %q", lines[1], "hxxps://evil[.]example[.]com")
	}
}

func TestWriteOutput_JSONToFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.json")
	if err := writeOutput(sampleResults, "json", out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, _ := os.ReadFile(out)
	var got []map[string]string
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("invalid JSON: %v\ncontent: %s", err, data)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 results, got %d", len(got))
	}
	if got[0]["input"] != "1.1.1.1" {
		t.Errorf("[0].input = %q, want %q", got[0]["input"], "1.1.1.1")
	}
	if got[0]["defanged"] != "1[.]1[.]1[.]1" {
		t.Errorf("[0].defanged = %q, want %q", got[0]["defanged"], "1[.]1[.]1[.]1")
	}
	if got[0]["type"] != "ip" {
		t.Errorf("[0].type = %q, want %q", got[0]["type"], "ip")
	}
}

func TestWriteOutput_JSONContainsAllFields(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.json")
	if err := writeOutput(sampleResults, "json", out); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(out)
	var got []map[string]string
	json.Unmarshal(data, &got)

	for i, r := range got {
		for _, field := range []string{"input", "defanged", "type"} {
			if _, ok := r[field]; !ok {
				t.Errorf("[%d] missing field %q", i, field)
			}
		}
	}
}

func TestWriteOutput_EmptyResults(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.json")
	if err := writeOutput([]defang.Result{}, "json", out); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(out)
	var got []map[string]string
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty array, got %v", got)
	}
}

// ── writeOutput unhappy paths ─────────────────────────────────────────────────

func TestWriteOutput_BadPath(t *testing.T) {
	err := writeOutput(sampleResults, "plain", "/nonexistent/dir/out.txt")
	if err == nil {
		t.Fatal("expected error for bad output path, got nil")
	}
}

func TestWriteOutput_UnknownFormatFallsBackToPlain(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.txt")
	if err := writeOutput(sampleResults, "csv", out); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(out)
	if !strings.Contains(string(data), "1[.]1[.]1[.]1") {
		t.Errorf("unknown format didn't fall back to plain; got: %s", data)
	}
	// Must not be JSON
	if strings.HasPrefix(strings.TrimSpace(string(data)), "[") {
		t.Error("unknown format produced JSON output, expected plain")
	}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func writeTempFile(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "defanger-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(content)
	f.Close()
	return f.Name()
}
