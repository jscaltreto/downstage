package lsp

import (
	"github.com/jscaltreto/downstage/internal/ast"
	"github.com/jscaltreto/downstage/internal/parser"
	"github.com/jscaltreto/downstage/internal/token"
	"go.lsp.dev/protocol"
)

// ComputeDocumentSymbols builds a hierarchical document outline from the AST.
func ComputeDocumentSymbols(doc *ast.Document, _ []*parser.ParseError) []protocol.DocumentSymbol {
	if doc == nil {
		return nil
	}

	var symbols []protocol.DocumentSymbol

	for _, n := range doc.Body {
		switch v := n.(type) {
		case *ast.Section:
			symbols = append(symbols, sectionSymbol(v))
		case *ast.DualDialogue:
			symbols = append(symbols, dialogueSymbol(v.Left))
			symbols = append(symbols, dialogueSymbol(v.Right))
		case *ast.Dialogue:
			symbols = append(symbols, dialogueSymbol(v))
		case *ast.Song:
			symbols = append(symbols, songSymbol(v))
		}
	}

	return symbols
}

func sectionSymbol(s *ast.Section) protocol.DocumentSymbol {
	r := toLSPRange(s.Range)
	name := sectionSymbolName(s)
	kind := sectionSymbolKind(s.Kind)

	sym := protocol.DocumentSymbol{
		Name:           name,
		Kind:           kind,
		Range:          r,
		SelectionRange: r,
	}

	// Add nested sections and characters as children.
	seen := make(map[string]bool)
	for _, child := range s.Children {
		switch cv := child.(type) {
		case *ast.Section:
			sym.Children = append(sym.Children, sectionSymbol(cv))
		case *ast.Song:
			sym.Children = append(sym.Children, songSymbol(cv))
		case *ast.DualDialogue:
			for _, dialogue := range []*ast.Dialogue{cv.Left, cv.Right} {
				if dialogue == nil || seen[dialogue.Character] {
					continue
				}
				seen[dialogue.Character] = true
				sym.Children = append(sym.Children, characterSymbol(dialogue.Character, dialogue.NodeRange()))
			}
		default:
			if charName := characterNameFromNode(child); charName != "" && !seen[charName] {
				seen[charName] = true
				sym.Children = append(sym.Children, characterSymbol(charName, child.NodeRange()))
			}
		}
	}

	return sym
}

func sectionSymbolKind(kind ast.SectionKind) protocol.SymbolKind {
	switch kind {
	case ast.SectionAct:
		return protocol.SymbolKindNamespace
	case ast.SectionScene:
		return protocol.SymbolKindClass
	case ast.SectionDramatisPersonae:
		return protocol.SymbolKindStruct
	default:
		return protocol.SymbolKindFile
	}
}

func dialogueSymbol(d *ast.Dialogue) protocol.DocumentSymbol {
	r := toLSPRange(d.Range)
	return protocol.DocumentSymbol{
		Name:           d.Character,
		Kind:           protocol.SymbolKindFunction,
		Range:          r,
		SelectionRange: r,
	}
}

func songSymbol(s *ast.Song) protocol.DocumentSymbol {
	r := toLSPRange(s.Range)
	name := songSymbolName(s)
	return protocol.DocumentSymbol{
		Name:           name,
		Kind:           protocol.SymbolKindFunction,
		Range:          r,
		SelectionRange: r,
	}
}

func characterSymbol(name string, rng token.Range) protocol.DocumentSymbol {
	r := toLSPRange(rng)
	return protocol.DocumentSymbol{
		Name:           name,
		Kind:           protocol.SymbolKindFunction,
		Range:          r,
		SelectionRange: r,
	}
}

func characterNameFromNode(n ast.Node) string {
	switch v := n.(type) {
	case *ast.Dialogue:
		return v.Character
	default:
		return ""
	}
}

func sectionSymbolName(s *ast.Section) string {
	if s == nil {
		return "Section"
	}

	switch s.Kind {
	case ast.SectionAct:
		return joinNumberAndTitle("Act", s.Number, s.Title)
	case ast.SectionScene:
		return joinNumberAndTitle("Scene", s.Number, s.Title)
	case ast.SectionDramatisPersonae:
		if s.Title != "" {
			return s.Title
		}
		return "Dramatis Personae"
	default:
		if s.Title != "" {
			return s.Title
		}
		if s.Number != "" {
			return s.Number
		}
		return "Section"
	}
}

// joinNumberAndTitle formats an Act/Scene label, keeping the number when both
// a number and title are present (e.g. "Act I: The Beginning").
func joinNumberAndTitle(prefix, number, title string) string {
	switch {
	case number != "" && title != "":
		return prefix + " " + number + ": " + title
	case number != "":
		return prefix + " " + number
	case title != "":
		return title
	default:
		return prefix
	}
}

func songSymbolName(s *ast.Song) string {
	if s == nil {
		return "Song"
	}

	suffix := " (song)"
	if s.ContinuedFromPrevious {
		suffix = " (song, cont'd)"
	}

	if s.Title != "" {
		return s.Title + suffix
	}

	if s.Number != "" {
		return "Song " + s.Number + suffix
	}

	if s.ContinuedFromPrevious {
		return "Song (cont'd)"
	}
	return "Song"
}
