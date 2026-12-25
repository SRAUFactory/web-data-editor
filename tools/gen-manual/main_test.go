package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdownToHTML(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains []string
	}{
		{
			name:  "headings and paragraph",
			input: "# Title\nIntro line.\n\n## Section\n### Sub",
			contains: []string{
				"<h1>Title</h1>",
				"<p>Intro line.</p>",
				"<h2>Section</h2>",
				"<h3>Sub</h3>",
			},
		},
		{
			name:  "unordered list with nested item",
			input: "* Item 1\n  * Sub item\n* Item 2",
			contains: []string{
				"<ul>",
				"<li>Item 1<ul>",
				"<li>Sub item</li>",
				"</ul></li>",
				"<li>Item 2</li>",
				"</ul>",
			},
		},
		{
			name:  "ordered list with inline code",
			input: "1. Click `新規作成`\n2. Click `作成`",
			contains: []string{
				"<ol>",
				"<li>Click <code>新規作成</code></li>",
				"<li>Click <code>作成</code></li>",
				"</ol>",
			},
		},
		{
			name:  "escapes html special characters",
			input: "# <script>alert(1)</script>\nUse `<b>tag</b>` safely",
			contains: []string{
				"<h1>&lt;script&gt;alert(1)&lt;/script&gt;</h1>",
				"<p>Use <code>&lt;b&gt;tag&lt;/b&gt;</code> safely</p>",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := markdownToHTML(tt.input)
			for _, want := range tt.contains {
				if !strings.Contains(got, want) {
					t.Errorf("expected output to contain %q\ngot:\n%s", want, got)
				}
			}
		})
	}
}

func TestGenerateManualFromFixture(t *testing.T) {
	inPath := filepath.Join("..", "..", "docs", "manual", "README.md")
	data, err := os.ReadFile(inPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", inPath, err)
	}
	doc, err := buildFullHTML(string(data), "en")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{
		"<!DOCTYPE html>",
		`<html lang="en">`,
		"<title>Manual - Web Data Editor</title>",
		"<h1>web-data-editor</h1>",
		"<h2>feature</h2>",
		"<code>新規作成</code>",
		"</html>",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("generated manual HTML missing %q", want)
		}
	}
}

func TestGenerateJapaneseManualFromFixture(t *testing.T) {
	inPath := filepath.Join("..", "..", "docs", "manual", "README.ja.md")
	data, err := os.ReadFile(inPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", inPath, err)
	}
	doc, err := buildFullHTML(string(data), "ja")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{
		"<!DOCTYPE html>",
		`<html lang="ja">`,
		"<title>マニュアル - Web Data Editor</title>",
		"<h1>web-data-editor</h1>",
		"<h2>主な機能</h2>",
		"<h2>使い方</h2>",
		"<code>新規作成</code>",
		"</html>",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("generated Japanese manual HTML missing %q", want)
		}
	}
}

func TestBuildFullHTML_Languages(t *testing.T) {
	tests := []struct {
		name      string
		lang      string
		wantLang  string
		wantTitle string
		wantErr   bool
	}{
		{
			name:      "english",
			lang:      "en",
			wantLang:  `<html lang="en">`,
			wantTitle: "<title>Manual - Web Data Editor</title>",
		},
		{
			name:      "japanese",
			lang:      "ja",
			wantLang:  `<html lang="ja">`,
			wantTitle: "<title>マニュアル - Web Data Editor</title>",
		},
		{
			name:    "unsupported language",
			lang:    "fr",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildFullHTML("# Test", tt.lang)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for lang %q, got nil", tt.lang)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !strings.Contains(got, tt.wantLang) {
				t.Errorf("expected output to contain %q", tt.wantLang)
			}
			if !strings.Contains(got, tt.wantTitle) {
				t.Errorf("expected output to contain %q", tt.wantTitle)
			}
		})
	}
}
