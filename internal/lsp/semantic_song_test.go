package lsp

import (
	"testing"

	"github.com/jscaltreto/downstage/internal/parser"
)

func TestSemanticTokens_ContinuedSongHasNoHeaderToken(t *testing.T) {
	src := "# Play\n\n## ACT I\n\n### SCENE 1\n\nSONG 1: Long Number\n\nBETTY\n  Baskets for the needy\n\n### SCENE 2\n\nLUANNE\n  Baskets for the poor\n\nSONG END\n"
	doc, errs := parser.Parse([]byte(src))
	if len(errs) != 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}

	var lines []int
	for _, node := range doc.Body {
		for _, tok := range extractTokens(node) {
			if tok.tokenType == tokenTypeKeyword {
				lines = append(lines, tok.line)
			}
		}
	}
	// Only the SONG marker (line 6) and SONG END (line 16), zero-based.
	if len(lines) != 2 || lines[0] != 6 || lines[1] != 16 {
		t.Fatalf("keyword tokens on lines %v, want [6 16]", lines)
	}
}
