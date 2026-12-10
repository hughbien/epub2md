package model

// NodeKind names the shape of one node; the values are readable strings, so
// test failures and logs show what a tree holds.
type NodeKind string

// The node kinds. Which fields carry meaning per kind is described on Node.
const (
	Text        NodeKind = "text"
	Emphasis    NodeKind = "emphasis"
	Strong      NodeKind = "strong"
	CodeInline  NodeKind = "code"
	Link        NodeKind = "link"
	Image       NodeKind = "image"
	Paragraph   NodeKind = "paragraph"
	Heading     NodeKind = "heading"
	Blockquote  NodeKind = "blockquote"
	List        NodeKind = "list"
	OrderedList NodeKind = "ordered-list"
	ListItem    NodeKind = "list-item"
	CodeBlock   NodeKind = "code-block"
)

// Node is one element of the intermediate tree between XHTML and Markdown.
// Which fields carry meaning depends on Kind:
//
//	Text: the already-collapsed run of characters
//	Emphasis, Strong: Children holds the inline nodes
//	CodeInline: Text is the code fragment
//	Link: Children holds the inline nodes, Href the external URL
//	Image: Text is the alt text, Href the document-relative source
//	Paragraph, ListItem: Children holds the inline nodes
//	Heading: Level is the authored level (h1 = 1), Children the inline nodes
//	Blockquote: Children holds the nested flow of blocks
//	List, OrderedList: Children holds ListItem nodes, a ListItem also holds
//	  nested List or OrderedList nodes after its inline content
//	CodeBlock: Text is the verbatim block content, newlines included
type Node struct {
	Kind     NodeKind
	Text     string
	Href     string
	Level    int
	Children []Node
}
