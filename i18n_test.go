package main

// TestProductionStringsAreEnglish guards the English fork against Chinese
// UI text creeping back into production sources. It parses every non-test
// Go file under gui/, internal/ and main.go and fails on any string
// literal containing CJK characters (Han, kana, CJK punctuation, fullwidth
// forms). Genuine Chinese data — the author's own alias line on the About
// page and the Xiaohongshu link glyph — is allowlisted.
//
// Regression test for the English translation of goFinder (a fork of
// aoyamashou/goFinder); run it with `go test .`.
import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// allowCJK are production string literals that are data, not UI copy: the
// author's alias line on the About page, the "书" glyph on the Xiaohongshu
// link button, and the ideographic space that separates menu titles from
// their keycaps (formatting, kept for keycap width).
var allowCJK = map[string]string{
	"aka. 狗大V | リョウ | aoyamashou | 性感玉米。": "author alias line (About page)",
	"书":                                    "Xiaohongshu link glyph",
	"　":                                    "ideographic space: menu keycap separator",
}

// hasCJK reports whether s contains Han, kana, CJK punctuation or
// fullwidth ASCII/punctuation.
func hasCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
			unicode.Is(unicode.Katakana, r) ||
			(r >= 0x3000 && r <= 0x303F) || // CJK symbols and punctuation
			(r >= 0xFF01 && r <= 0xFF60) { // fullwidth forms
			return true
		}
	}
	return false
}

func TestProductionStringsAreEnglish(t *testing.T) {
	fset := token.NewFileSet()
	var bad []string
	roots := []string{"gui", "internal", "main.go"}
	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			switch info.Name() {
			case "site", "scripts", "resources", "docs", "Codex", ".git", ".agents", "build":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		ok := false
		for _, r := range roots {
			if path == r || strings.HasPrefix(path, r+string(filepath.Separator)) {
				ok = true
			}
		}
		if !ok {
			return nil
		}
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			bad = append(bad, path+": parse: "+perr.Error())
			return nil
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			var s string
			if len(lit.Value) >= 2 && lit.Value[0] == '`' {
				s = lit.Value[1 : len(lit.Value)-1]
			} else if v, qerr := strconv.Unquote(lit.Value); qerr == nil {
				s = v
			} else {
				s = lit.Value
			}
			if hasCJK(s) {
				if _, allowed := allowCJK[s]; allowed {
					return true
				}
				pos := fset.Position(lit.Pos())
				bad = append(bad, pos.String()+": "+strconv.Quote(s))
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if len(bad) > 0 {
		t.Errorf("found %d Chinese string literals in production sources (translation regression):\n%s",
			len(bad), strings.Join(bad, "\n"))
	}
}
