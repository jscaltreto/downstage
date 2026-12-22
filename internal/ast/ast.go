package ast

import (
	"github.com/jscaltreto/downstage/internal/token"
)

// Node is the interface all AST nodes implement.
type Node interface {
	NodeRange() token.Range
	nodeType() string
}

// Inline represents inline content nodes.
type Inline interface {
	Node
	inlineNode()
}

// --- Document (root) ---

var _ Node = (*Document)(nil)

// Document is the root AST node.
type Document struct {
	TitlePage *TitlePage
	Body      []Node
	Range     token.Range
}

func (d *Document) NodeRange() token.Range { return d.Range }
func (d *Document) nodeType() string       { return "Document" }

// --- TitlePage ---

var _ Node = (*TitlePage)(nil)

// TitlePage holds metadata key-value pairs.
type TitlePage struct {
	Entries []KeyValue
	Range   token.Range
}

func (t *TitlePage) NodeRange() token.Range { return t.Range }
func (t *TitlePage) nodeType() string       { return "TitlePage" }

// KeyValue is a single title page entry.
type KeyValue struct {
	Key          string
	Value        string
	ValueInlines []Inline
	Range        token.Range
}

// --- Section ---

// SectionKind classifies the semantic role of a section.
type SectionKind int

const (
	SectionGeneric          SectionKind = iota // arbitrary prose (notes, credits, etc.)
	SectionAct                                 // ## ACT ...
	SectionScene                               // ### SCENE ... or ## non-ACT heading inside an act
	SectionDramatisPersonae                    // # Dramatis Personae
)

var _ Node = (*Section)(nil)

// Section represents a headed content block. All # / ## / ### headings
// produce Section nodes; the Kind field carries semantic meaning.
type Section struct {
	Kind         SectionKind
	Level        int              // 1 (#), 2 (##), 3 (###)
	Title        string           // heading text (e.g. "ACT I", "Playwright's Notes")
	Number       string           // act/scene number (e.g. "I", "1") — empty for generic
	Metadata     *TitlePage       `json:",omitempty"` // optional metadata directly under a top-level section heading
	Children     []Node           // nested sections + content (dialogue, directions, songs, etc.)
	Characters   []Character      // populated only for SectionDramatisPersonae
	Groups       []CharacterGroup // populated only for SectionDramatisPersonae
	Lines        []SectionLine    // populated only for SectionGeneric (prose content)
	Range        token.Range
	headingRange token.Range
	order        []sectionItemRef
}

func (s *Section) NodeRange() token.Range { return s.Range }
func (s *Section) nodeType() string       { return "Section" }
func (s *Section) HeadingRange() token.Range {
	if isZeroRange(s.headingRange) {
		return s.Range
	}
	return s.headingRange
}

func isZeroRange(r token.Range) bool {
	return r.Start == (token.Position{}) && r.End == (token.Position{})
}
func (s *Section) SetHeadingRange(r token.Range) { s.headingRange = r }

func (s *Section) AppendChild(child Node) {
	s.Children = append(s.Children, child)
	s.order = append(s.order, sectionItemRef{kind: SectionItemNode, index: len(s.Children) - 1})
}

// WrapLastTwoChildren replaces the last two adjacent child items in the section
// ordering with a single node. It returns false when the last two children are
// not consecutive rendered items, such as when prose lines appear between them.
func (s *Section) WrapLastTwoChildren(replacement Node) bool {
	n := len(s.Children)
	if n < 2 {
		return false
	}
	if len(s.order) < 2 {
		return false
	}

	prev := s.order[len(s.order)-2]
	last := s.order[len(s.order)-1]
	if prev.kind != SectionItemNode || last.kind != SectionItemNode {
		return false
	}
	if prev.index != n-2 || last.index != n-1 {
		return false
	}
	s.Children[n-2] = replacement
	s.Children = s.Children[:n-1]
	s.order = s.order[:len(s.order)-1]
	return true
}

func (s *Section) AppendLine(line SectionLine) {
	s.Lines = append(s.Lines, line)
	s.order = append(s.order, sectionItemRef{kind: SectionItemLine, index: len(s.Lines) - 1})
}

func (s *Section) OrderedItems() []SectionItem {
	if len(s.order) == 0 {
		items := make([]SectionItem, 0, len(s.Children)+len(s.Lines))
		for i := range s.Children {
			items = append(items, SectionItem{Kind: SectionItemNode, Node: s.Children[i]})
		}
		for i := range s.Lines {
			items = append(items, SectionItem{Kind: SectionItemLine, Line: &s.Lines[i]})
		}
		return items
	}

	items := make([]SectionItem, 0, len(s.order))
	for _, ref := range s.order {
		switch ref.kind {
		case SectionItemNode:
			items = append(items, SectionItem{Kind: ref.kind, Node: s.Children[ref.index]})
		case SectionItemLine:
			items = append(items, SectionItem{Kind: ref.kind, Line: &s.Lines[ref.index]})
		}
	}
	return items
}

func (s *Section) TrimTrailingBlankLines() {
	for len(s.Lines) > 0 && len(s.Lines[len(s.Lines)-1].Content) == 0 {
		lastLineIndex := len(s.Lines) - 1
		if len(s.order) > 0 {
			filtered := s.order[:0]
			for _, ref := range s.order {
				if ref.kind == SectionItemLine && ref.index == lastLineIndex {
					continue
				}
				filtered = append(filtered, ref)
			}
			s.order = filtered
		}
		s.Lines = s.Lines[:len(s.Lines)-1]
	}
}

// SectionLine is a single line of prose content in a generic section.
type SectionLine struct {
	Content []Inline
	Range   token.Range
}

type SectionItemKind int

const (
	SectionItemNode SectionItemKind = iota
	SectionItemLine
)

type SectionItem struct {
	Kind SectionItemKind
	Node Node
	Line *SectionLine
}

type sectionItemRef struct {
	kind  SectionItemKind
	index int
}

// Character describes a character entry in the dramatis personae.
type Character struct {
	Name               string
	Aliases            []string
	Description        string
	DescriptionInlines []Inline
	Range              token.Range
	// nameRange covers the primary name token within Range.
	nameRange token.Range
	// aliasRanges covers each alias token, in alias order.
	aliasRanges []token.Range
}

// NameRange returns the source range of the primary name token.
func (c Character) NameRange() token.Range {
	if !isZeroRange(c.nameRange) {
		return c.nameRange
	}
	r := c.Range
	r.End = r.Start
	r.End.Column += token.UTF16Len(c.Name)
	r.End.Offset += len(c.Name)
	return r
}

// SetNameRange records the primary name range.
func (c *Character) SetNameRange(r token.Range) { c.nameRange = r }

// AliasRange returns the source range of the alias at index i.
func (c Character) AliasRange(i int) token.Range {
	if i < 0 || i >= len(c.aliasRanges) {
		return token.Range{}
	}
	return c.aliasRanges[i]
}

// SetAliasRanges records alias ranges in alias order.
func (c *Character) SetAliasRanges(rs []token.Range) { c.aliasRanges = rs }

// CharacterGroup is a named group of characters.
type CharacterGroup struct {
	Name       string
	Characters []Character
	Range      token.Range
}

// FindDramatisPersonae searches the body for a SectionDramatisPersonae node.
func FindDramatisPersonae(body []Node) *Section {
	return FindDramatisPersonaeInNodes(body)
}

func FindDramatisPersonaeInNodes(nodes []Node) *Section {
	for _, node := range nodes {
		s, ok := node.(*Section)
		if !ok {
			continue
		}
		if s.Kind == SectionDramatisPersonae {
			return s
		}
		if child := FindDramatisPersonaeInNodes(s.Children); child != nil {
			return child
		}
	}
	return nil
}

func FindDramatisPersonaeInSection(section *Section) *Section {
	if section == nil {
		return nil
	}
	return FindDramatisPersonaeInNodes(section.Children)
}

func FindTopLevelSection(body []Node, line int) *Section {
	var last *Section
	for _, node := range body {
		s, ok := node.(*Section)
		if !ok || s.Level != 1 {
			continue
		}
		if s.Range.Start.Line > line {
			break
		}
		last = s
	}
	return last
}

// AllCharacters returns all characters from a DramatisPersonae section,
// including those in groups.
func (s *Section) AllCharacters() []Character {
	if s.Kind != SectionDramatisPersonae {
		return nil
	}
	var chars []Character
	chars = append(chars, s.Characters...)
	for _, g := range s.Groups {
		chars = append(chars, g.Characters...)
	}
	return chars
}

// --- Dialogue ---

var _ Node = (*Dialogue)(nil)

// Dialogue represents character dialogue.
type Dialogue struct {
	Character string
	// Annotation is a cue modifier written on the character line itself,
	// such as the `V.O.` in `ALICE (V.O.)`. It is stored without its
	// parentheses and kept out of Character so character lookups, renames,
	// and dramatis matching still see the bare name. Renderers append it
	// to the displayed cue; see CueName.
	Annotation           string `json:",omitempty"`
	Parenthetical        string
	parentheticalInlines []Inline
	Lines                []DialogueLine
	Range                token.Range
	nameRange            token.Range
	parentheticalRange   token.Range
	// Forced is true when the cue was written with the `@` prefix. The prefix
	// is stripped from Character, but callers that need to distinguish a
	// forced cue from a naturally-recognized one (e.g. to suppress the
	// "unknown character" LSP diagnostic) can read this flag. It is excluded
	// from JSON so the public `downstage parse` output stays stable.
	Forced bool `json:"-"`
}

func (d *Dialogue) NodeRange() token.Range { return d.Range }
func (d *Dialogue) nodeType() string       { return "Dialogue" }

// CueName returns the cue as it should be displayed: the character name plus
// any annotation, e.g. `ALICE (V.O.)`.
func (d *Dialogue) CueName() string {
	if d.Annotation == "" {
		return d.Character
	}
	return d.Character + " (" + d.Annotation + ")"
}
func (d *Dialogue) NameRange() token.Range {
	if isZeroRange(d.nameRange) {
		r := d.Range
		r.End = r.Start
		r.End.Column += token.UTF16Len(d.Character)
		r.End.Offset += len(d.Character)
		return r
	}
	return d.nameRange
}
func (d *Dialogue) SetNameRange(r token.Range) {
	d.nameRange = r
}
func (d *Dialogue) ParentheticalRange() token.Range {
	return d.parentheticalRange
}
func (d *Dialogue) SetParentheticalRange(r token.Range) {
	d.parentheticalRange = r
}
func (d *Dialogue) ParentheticalInlines() []Inline {
	return d.parentheticalInlines
}
func (d *Dialogue) SetParentheticalInlines(inlines []Inline) {
	d.parentheticalInlines = inlines
}

// --- Dual Dialogue ---

var _ Node = (*DualDialogue)(nil)

// DualDialogue represents two dialogue blocks spoken simultaneously, rendered side-by-side.
type DualDialogue struct {
	Left  *Dialogue
	Right *Dialogue
	Range token.Range
}

func (d *DualDialogue) NodeRange() token.Range { return d.Range }
func (d *DualDialogue) nodeType() string       { return "DualDialogue" }

// DialogueLine is a single line of dialogue.
type DialogueLine struct {
	Content []Inline
	IsVerse bool
	Range   token.Range
}

// --- StageDirection ---

var _ Node = (*StageDirection)(nil)

// StageDirection is a standalone stage direction.
// Continuation is true when this direction immediately follows another
// with no blank lines between them (adjacent lines in source).
type StageDirection struct {
	Content      []Inline
	Continuation bool
	Range        token.Range
}

func (sd *StageDirection) NodeRange() token.Range { return sd.Range }
func (sd *StageDirection) nodeType() string       { return "StageDirection" }

// --- Callout ---

var _ Node = (*Callout)(nil)

// Callout is a non-structural highlighted body block.
// Continuation is true when this callout immediately follows another
// with no blank lines between them (adjacent lines in source).
type Callout struct {
	Content      []Inline
	Continuation bool
	Range        token.Range
}

func (c *Callout) NodeRange() token.Range { return c.Range }
func (c *Callout) nodeType() string       { return "Callout" }

// --- Song ---

var _ Node = (*Song)(nil)

// Song represents a song section.
//
// A song may run across scene headings within an act: it ends at SONG END,
// not at the end of its scene. Such a song is one Song node per section it
// touches. The first part has ContinuesInNext set, the last part has
// ContinuedFromPrevious set, and any part between them has both. Only the
// last part has an end range. Every part carries the song's Number and Title.
type Song struct {
	Number  string
	Title   string
	Content []Node
	// ContinuedFromPrevious is true when this part carries on a song that began before
	// a heading.
	ContinuedFromPrevious bool `json:",omitempty"`
	// ContinuesInNext is true when the song carries on past the next heading, so
	// this part has no SONG END of its own.
	ContinuesInNext bool `json:",omitempty"`
	Range           token.Range
	endRange        token.Range
}

func (s *Song) NodeRange() token.Range { return s.Range }
func (s *Song) nodeType() string       { return "Song" }

// EndRange returns the source range of the closing "SONG END" marker, or a
// zero range when the song was unterminated.
func (s *Song) EndRange() token.Range { return s.endRange }
func (s *Song) SetEndRange(r token.Range) {
	s.endRange = r
}

// --- VerseBlock ---

var _ Node = (*VerseBlock)(nil)

// VerseBlock is a block of verse lines.
type VerseBlock struct {
	Lines []VerseLine
	Range token.Range
}

func (vb *VerseBlock) NodeRange() token.Range { return vb.Range }
func (vb *VerseBlock) nodeType() string       { return "VerseBlock" }

// VerseLine is a single verse line.
type VerseLine struct {
	Content []Inline
	Range   token.Range
}

// --- Comment ---

var _ Node = (*Comment)(nil)

// Comment represents a line or block comment.
type Comment struct {
	Text  string
	Block bool
	Range token.Range
}

func (c *Comment) NodeRange() token.Range { return c.Range }
func (c *Comment) nodeType() string       { return "Comment" }

// --- PageBreak ---

var _ Node = (*PageBreak)(nil)

// PageBreak represents a page break marker.
type PageBreak struct {
	Range token.Range
}

func (pb *PageBreak) NodeRange() token.Range { return pb.Range }
func (pb *PageBreak) nodeType() string       { return "PageBreak" }

// --- Inline nodes ---

var _ Inline = (*TextNode)(nil)

// TextNode is plain text content.
type TextNode struct {
	Value string
	Range token.Range
}

func (t *TextNode) NodeRange() token.Range { return t.Range }
func (t *TextNode) nodeType() string       { return "TextNode" }
func (t *TextNode) inlineNode()            {}

var _ Inline = (*BoldNode)(nil)

// BoldNode is bold formatted text.
type BoldNode struct {
	Content []Inline
	Range   token.Range
}

func (b *BoldNode) NodeRange() token.Range { return b.Range }
func (b *BoldNode) nodeType() string       { return "BoldNode" }
func (b *BoldNode) inlineNode()            {}

var _ Inline = (*ItalicNode)(nil)

// ItalicNode is italic formatted text.
type ItalicNode struct {
	Content []Inline
	Range   token.Range
}

func (i *ItalicNode) NodeRange() token.Range { return i.Range }
func (i *ItalicNode) nodeType() string       { return "ItalicNode" }
func (i *ItalicNode) inlineNode()            {}

var _ Inline = (*BoldItalicNode)(nil)

// BoldItalicNode is bold+italic formatted text.
type BoldItalicNode struct {
	Content []Inline
	Range   token.Range
}

func (bi *BoldItalicNode) NodeRange() token.Range { return bi.Range }
func (bi *BoldItalicNode) nodeType() string       { return "BoldItalicNode" }
func (bi *BoldItalicNode) inlineNode()            {}

var _ Inline = (*UnderlineNode)(nil)

// UnderlineNode is underlined text.
type UnderlineNode struct {
	Content []Inline
	Range   token.Range
}

func (u *UnderlineNode) NodeRange() token.Range { return u.Range }
func (u *UnderlineNode) nodeType() string       { return "UnderlineNode" }
func (u *UnderlineNode) inlineNode()            {}

var _ Inline = (*StrikethroughNode)(nil)

// StrikethroughNode is strikethrough text.
type StrikethroughNode struct {
	Content []Inline
	Range   token.Range
}

func (s *StrikethroughNode) NodeRange() token.Range { return s.Range }
func (s *StrikethroughNode) nodeType() string       { return "StrikethroughNode" }
func (s *StrikethroughNode) inlineNode()            {}

var _ Inline = (*InlineDirectionNode)(nil)

// InlineDirectionNode is an inline stage direction within dialogue.
type InlineDirectionNode struct {
	Content []Inline
	Range   token.Range
}

func (id *InlineDirectionNode) NodeRange() token.Range { return id.Range }
func (id *InlineDirectionNode) nodeType() string       { return "InlineDirectionNode" }
func (id *InlineDirectionNode) inlineNode()            {}
