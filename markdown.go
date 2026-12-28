package main

import (
	"bytes"
	"errors"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
	xhtml "golang.org/x/net/html"
)

func parseMarkdown(data []byte) (importDoc, error) {
	markdown := goldmark.New(
		goldmark.WithExtensions(extension.Table),
		goldmark.WithRendererOptions(goldmarkhtml.WithUnsafe()),
	)
	var rendered bytes.Buffer
	if err := markdown.Convert(data, &rendered); err != nil {
		return importDoc{}, errors.New("could not parse Markdown")
	}
	document, err := xhtml.Parse(&rendered)
	if err != nil {
		return importDoc{}, errors.New("could not parse imported HTML")
	}
	body := findHTMLNode(document, "body")
	if body == nil {
		body = document
	}
	blocks := convertHTMLBlocks(htmlChildren(body), "")
	if len(blocks) == 0 {
		blocks = []importNode{importParagraph()}
	}
	return importDoc{Type: "doc", Content: blocks}, nil
}

func findHTMLNode(node *xhtml.Node, name string) *xhtml.Node {
	if node == nil {
		return nil
	}
	if node.Type == xhtml.ElementNode && node.Data == name {
		return node
	}
	for _, child := range htmlChildren(node) {
		if found := findHTMLNode(child, name); found != nil {
			return found
		}
	}
	return nil
}

func htmlChildren(node *xhtml.Node) []*xhtml.Node {
	children := make([]*xhtml.Node, 0)
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		children = append(children, child)
	}
	return children
}

func htmlAttribute(node *xhtml.Node, name string) string {
	if node == nil {
		return ""
	}
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, name) {
			return attr.Val
		}
	}
	return ""
}

func htmlStyle(node *xhtml.Node, property string) string {
	for _, declaration := range strings.Split(htmlAttribute(node, "style"), ";") {
		parts := strings.SplitN(declaration, ":", 2)
		if len(parts) == 2 && strings.EqualFold(strings.TrimSpace(parts[0]), property) {
			return strings.TrimSpace(parts[1])
		}
	}
	return ""
}

func htmlAlignment(node *xhtml.Node) string {
	if alignment := normalizeImportAlignment(htmlAttribute(node, "align")); alignment != "" {
		return alignment
	}
	return normalizeImportAlignment(htmlStyle(node, "text-align"))
}

func convertHTMLBlocks(nodes []*xhtml.Node, inheritedAlignment string) []importNode {
	blocks := make([]importNode, 0)
	inline := make([]importNode, 0)
	flushInline := func(alignment string) {
		if len(inline) == 0 {
			return
		}
		paragraph := importParagraph(inline...)
		if alignment != "" {
			paragraph.Attrs = map[string]any{"textAlign": alignment}
		}
		blocks = append(blocks, paragraph)
		inline = make([]importNode, 0)
	}

	for _, node := range nodes {
		if node.Type == xhtml.TextNode {
			if strings.TrimSpace(node.Data) != "" {
				inline = append(inline, convertHTMLInline([]*xhtml.Node{node}, nil)...)
			}
			continue
		}
		if node.Type != xhtml.ElementNode {
			continue
		}
		tag := strings.ToLower(node.Data)
		alignment := htmlAlignment(node)
		if alignment == "" {
			alignment = inheritedAlignment
		}
		switch tag {
		case "p", "h1", "h2", "h3":
			flushInline(alignment)
			nodeType := "paragraph"
			if tag != "p" {
				nodeType = "heading"
			}
			block := importBlock(nodeType, convertHTMLInline(htmlChildren(node), nil)...)
			attrs := make(map[string]any)
			if nodeType == "heading" {
				attrs["level"] = int(tag[1] - '0')
			}
			if alignment != "" {
				attrs["textAlign"] = alignment
			}
			if len(attrs) > 0 {
				block.Attrs = attrs
			}
			blocks = append(blocks, block)
		case "div", "section", "article", "header", "footer", "main":
			flushInline(alignment)
			if hasHTMLBlockChildren(htmlChildren(node)) {
				blocks = append(blocks, convertHTMLBlocks(htmlChildren(node), alignment)...)
			} else {
				paragraph := importParagraph(convertHTMLInline(htmlChildren(node), nil)...)
				if alignment != "" {
					paragraph.Attrs = map[string]any{"textAlign": alignment}
				}
				blocks = append(blocks, paragraph)
			}
		case "blockquote":
			flushInline(alignment)
			blocks = append(blocks, importBlock("blockquote", convertHTMLBlocks(htmlChildren(node), alignment)...))
		case "pre":
			flushInline(alignment)
			blocks = append(blocks, importBlock("codeBlock", importText(htmlText(node))))
		case "ul", "ol":
			flushInline(alignment)
			blocks = append(blocks, convertHTMLList(node))
		case "table":
			flushInline(alignment)
			if table := convertHTMLTable(node); table != nil {
				blocks = append(blocks, *table)
			}
		case "hr":
			flushInline(alignment)
			blocks = append(blocks, importBlock("horizontalRule"))
		case "br":
			inline = append(inline, importBlock("hardBreak"))
		default:
			inline = append(inline, convertHTMLInline([]*xhtml.Node{node}, nil)...)
		}
	}
	flushInline(inheritedAlignment)
	return blocks
}

func hasHTMLBlockChildren(nodes []*xhtml.Node) bool {
	for _, node := range nodes {
		if node.Type != xhtml.ElementNode {
			continue
		}
		switch strings.ToLower(node.Data) {
		case "p", "div", "section", "article", "ul", "ol", "pre", "blockquote", "table", "h1", "h2", "h3", "hr":
			return true
		}
	}
	return false
}

func convertHTMLInline(nodes []*xhtml.Node, marks []importMark) []importNode {
	result := make([]importNode, 0)
	for _, node := range nodes {
		if node.Type == xhtml.TextNode {
			text := strings.ReplaceAll(node.Data, "\r", "")
			text = strings.ReplaceAll(text, "\n", " ")
			if text != "" {
				result = append(result, importText(text, marks...))
			}
			continue
		}
		if node.Type != xhtml.ElementNode {
			continue
		}
		tag := strings.ToLower(node.Data)
		if tag == "br" {
			result = append(result, importBlock("hardBreak"))
			continue
		}
		inlineMarks := marks
		switch tag {
		case "strong", "b":
			inlineMarks = addImportMark(inlineMarks, "bold")
		case "em", "i":
			inlineMarks = addImportMark(inlineMarks, "italic")
		case "u":
			inlineMarks = addImportMark(inlineMarks, "underline")
		case "s", "strike", "del":
			inlineMarks = addImportMark(inlineMarks, "strike")
		case "code":
			inlineMarks = addImportMark(inlineMarks, "code")
		case "span":
			if strings.EqualFold(htmlStyle(node, "font-weight"), "bold") || strings.EqualFold(htmlStyle(node, "font-weight"), "700") {
				inlineMarks = addImportMark(inlineMarks, "bold")
			}
			if strings.EqualFold(htmlStyle(node, "font-style"), "italic") {
				inlineMarks = addImportMark(inlineMarks, "italic")
			}
			if strings.Contains(strings.ToLower(htmlStyle(node, "text-decoration")), "underline") {
				inlineMarks = addImportMark(inlineMarks, "underline")
			}
		}
		result = append(result, convertHTMLInline(htmlChildren(node), inlineMarks)...)
	}
	return result
}

func htmlText(node *xhtml.Node) string {
	if node == nil {
		return ""
	}
	if node.Type == xhtml.TextNode {
		return node.Data
	}
	var result strings.Builder
	for _, child := range htmlChildren(node) {
		result.WriteString(htmlText(child))
	}
	return result.String()
}

func convertHTMLList(node *xhtml.Node) importNode {
	listType := "bulletList"
	if strings.EqualFold(node.Data, "ol") {
		listType = "orderedList"
	}
	items := make([]importNode, 0)
	for _, child := range htmlChildren(node) {
		if child.Type != xhtml.ElementNode || !strings.EqualFold(child.Data, "li") {
			continue
		}
		content := convertHTMLBlocks(htmlChildren(child), "")
		if len(content) == 0 {
			content = []importNode{importParagraph()}
		}
		items = append(items, importBlock("listItem", content...))
	}
	return importBlock(listType, items...)
}

func convertHTMLTable(node *xhtml.Node) *importNode {
	rows := make([]importNode, 0)
	var collectRows func(*xhtml.Node)
	collectRows = func(current *xhtml.Node) {
		for _, child := range htmlChildren(current) {
			if child.Type != xhtml.ElementNode {
				continue
			}
			if strings.EqualFold(child.Data, "tr") {
				cells := make([]importNode, 0)
				for _, cell := range htmlChildren(child) {
					if cell.Type != xhtml.ElementNode || (!strings.EqualFold(cell.Data, "td") && !strings.EqualFold(cell.Data, "th")) {
						continue
					}
					content := convertHTMLBlocks(htmlChildren(cell), htmlAlignment(cell))
					if len(content) == 0 {
						content = []importNode{importParagraph()}
					}
					cellType := "tableCell"
					if strings.EqualFold(cell.Data, "th") {
						cellType = "tableHeader"
					}
					cells = append(cells, importBlock(cellType, content...))
				}
				if len(cells) > 0 {
					rows = append(rows, importBlock("tableRow", cells...))
				}
				continue
			}
			collectRows(child)
		}
	}
	collectRows(node)
	if len(rows) == 0 {
		return nil
	}
	result := importBlock("table", rows...)
	return &result
}
