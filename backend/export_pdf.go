package main

import (
	"bytes"
	"embed"
	"fmt"
	"strings"

	"github.com/signintech/gopdf"
)

//go:embed assets/*
var exportFontFiles embed.FS

const pdfLeft = 50.0
const pdfRight = 545.0
const pdfTop = 50.0
const pdfBottom = 790.0
const pdfBodySize = 11.0
const pdfParagraphAfter = 8.0

type pdfExportWriter struct {
	pdf *gopdf.GoPdf
	y   float64
}

func exportPDF(document importDoc, title string) ([]byte, error) {
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{Unit: gopdf.UnitPT, PageSize: *gopdf.PageSizeA4})
	if title == "" {
		title = "document"
	}
	pdf.SetInfo(gopdf.PdfInfo{Title: title, Creator: "Nota", Producer: "Nota"})
	pdf.AddPage()
	pdf.SetMargins(pdfLeft, pdfTop, 50, 50)
	fonts := []struct {
		family string
		file   string
		style  int
	}{
		{"Inter", "Inter-Regular.ttf", gopdf.Regular},
		{"Inter", "Inter-Bold.ttf", gopdf.Bold},
		{"Inter", "Inter-Italic.ttf", gopdf.Italic},
		{"Inter", "Inter-BoldItalic.ttf", gopdf.Bold | gopdf.Italic},
		{"NotoSansMono", "NotoSansMono-Regular.ttf", gopdf.Regular},
	}
	for _, font := range fonts {
		data, err := exportFontFiles.ReadFile("assets/" + font.file)
		if err != nil {
			return nil, err
		}
		option := gopdf.TtfOption{Style: font.style, OnGlyphNotFoundSubstitute: gopdf.DefaultOnGlyphNotFoundSubstitute}
		if err := pdf.AddTTFFontDataWithOption(font.family, data, option); err != nil {
			return nil, err
		}
	}
	pdf.SetTextColor(35, 35, 35)
	writer := &pdfExportWriter{pdf: pdf, y: pdfTop}
	if err := writer.writeBlocks(document.Content, 0); err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	if err := pdf.Write(&buffer); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func (writer *pdfExportWriter) writeBlocks(nodes []importNode, indent float64) error {
	for _, node := range nodes {
		switch node.Type {
		case "paragraph":
			if err := writer.writeParagraph(node, indent, false); err != nil {
				return err
			}
		case "heading":
			if err := writer.writeParagraph(node, indent, true); err != nil {
				return err
			}
		case "bulletList", "orderedList":
			if err := writer.writeList(node, indent); err != nil {
				return err
			}
		case "codeBlock":
			if err := writer.writeCodeBlock(node, indent); err != nil {
				return err
			}
		case "blockquote":
			if writer.y > pdfTop {
				writer.addSpacing(6)
			}
			if err := writer.writeBlocks(node.Content, indent+18); err != nil {
				return err
			}
			writer.addSpacing(6)
		case "table":
			if err := writer.writeTable(node, indent); err != nil {
				return err
			}
		case "horizontalRule":
			writer.writeHorizontalRule(indent)
		default:
			if err := writer.writeBlocks(node.Content, indent); err != nil {
				return err
			}
		}
	}
	return nil
}

func (writer *pdfExportWriter) writeParagraph(node importNode, indent float64, heading bool) error {
	size := pdfBodySize
	before := 0.0
	after := pdfParagraphAfter
	if heading {
		level := importNodeLevel(node)
		switch level {
		case 1:
			size = 20
			before = 18
			after = 10
		case 2:
			size = 16
			before = 14
			after = 8
		default:
			size = 14
			before = 10
			after = 6
		}
		if writer.y > pdfTop {
			if writer.y+before+size*1.45 > pdfBottom {
				writer.newPage()
			} else {
				writer.y += before
			}
		}
	}
	if err := writer.writeInlineParagraph(node, indent, heading, ""); err != nil {
		return err
	}
	writer.addSpacing(after)
	return nil
}

func (writer *pdfExportWriter) writeList(node importNode, indent float64) error {
	for index, item := range node.Content {
		prefix := "• "
		if node.Type == "orderedList" {
			prefix = fmt.Sprintf("%d. ", index+1)
		}
		wrote := false
		for _, child := range item.Content {
			if child.Type == "bulletList" || child.Type == "orderedList" {
				if err := writer.writeBlocks([]importNode{child}, indent+30); err != nil {
					return err
				}
				continue
			}
			if child.Type == "paragraph" || child.Type == "heading" {
				childPrefix := ""
				if !wrote {
					childPrefix = prefix
					wrote = true
				}
				if err := writer.writeInlineParagraph(child, indent+18, child.Type == "heading", childPrefix); err != nil {
					return err
				}
				continue
			}
			text := pdfNodeText(child)
			if !wrote {
				text = prefix + text
				wrote = true
			}
			if err := writer.writeText(text, "Inter", pdfRegularStyle(child), pdfBodySize, "", indent+18); err != nil {
				return err
			}
		}
		if !wrote && pdfNodeText(item) != "" {
			if err := writer.writeText(prefix+pdfNodeText(item), "Inter", pdfRegularStyle(item), pdfBodySize, "", indent+18); err != nil {
				return err
			}
		}
		writer.addSpacing(3)
	}
	writer.addSpacing(4)
	return nil
}

func (writer *pdfExportWriter) writeText(text, family string, style int, size float64, alignment string, indent float64) error {
	if err := writer.pdf.SetFontWithStyle(family, style, size); err != nil {
		return err
	}
	width := pdfRight - pdfLeft - indent
	if width <= 0 {
		return nil
	}
	for _, rawLine := range strings.Split(text, "\n") {
		if strings.TrimSpace(rawLine) == "" {
			writer.y += size * 1.35
			continue
		}
		lines, err := writer.pdf.SplitTextWithWordWrap(rawLine, width)
		if err != nil {
			return err
		}
		if len(lines) == 0 {
			lines = []string{""}
		}
		for _, line := range lines {
			if strings.TrimSpace(line) == "" {
				writer.y += size * 1.35
				continue
			}
			lineHeight := size * 1.45
			writer.ensureSpace(lineHeight)
			lineWidth, err := writer.pdf.MeasureTextWidth(line)
			if err != nil {
				return err
			}
			x := pdfLeft + indent
			switch alignment {
			case "center":
				x = pdfLeft + indent + (width-lineWidth)/2
			case "right":
				x = pdfRight - lineWidth
			}
			writer.pdf.SetXY(x, writer.y+size*1.2)
			if err := writer.pdf.Text(line); err != nil {
				return err
			}
			writer.y += lineHeight
		}
	}
	return nil
}

func (writer *pdfExportWriter) writeCodeBlock(node importNode, indent float64) error {
	if writer.y > pdfTop {
		writer.addSpacing(8)
	}
	if err := writer.pdf.SetFontWithStyle("NotoSansMono", gopdf.Regular, 9); err != nil {
		return err
	}
	const lineHeight = 13.0
	const padding = 8.0
	width := pdfRight - pdfLeft - indent - padding*2
	lines := make([]string, 0)
	for _, rawLine := range strings.Split(pdfNodeText(node), "\n") {
		if strings.TrimSpace(rawLine) == "" {
			lines = append(lines, "")
			continue
		}
		wrapped, err := writer.pdf.SplitTextWithWordWrap(rawLine, width)
		if err != nil {
			return err
		}
		if len(wrapped) == 0 {
			lines = append(lines, "")
		} else {
			lines = append(lines, wrapped...)
		}
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	for start := 0; start < len(lines); {
		if writer.y+padding*2+lineHeight+8 > pdfBottom {
			writer.newPage()
		}
		available := int((pdfBottom - writer.y - padding*2 - 8) / lineHeight)
		if available < 1 {
			writer.newPage()
			available = int((pdfBottom - writer.y - padding*2 - 8) / lineHeight)
		}
		count := len(lines) - start
		if count > available {
			count = available
		}
		height := float64(count)*lineHeight + padding*2
		x := pdfLeft + indent
		y := writer.y
		writer.pdf.SetFillColor(243, 244, 246)
		writer.pdf.RectFromUpperLeftWithStyle(x, y, width+padding*2, height, "F")
		writer.pdf.SetStrokeColor(212, 212, 212)
		writer.pdf.SetLineWidth(0.5)
		writer.pdf.RectFromUpperLeftWithStyle(x, y, width+padding*2, height, "D")
		writer.pdf.SetTextColor(55, 65, 81)
		for index := 0; index < count; index++ {
			line := lines[start+index]
			if strings.TrimSpace(line) == "" {
				continue
			}
			writer.pdf.SetXY(x+padding, y+padding+9+float64(index)*lineHeight)
			if err := writer.pdf.Text(line); err != nil {
				return err
			}
		}
		writer.pdf.SetTextColor(35, 35, 35)
		writer.y = y + height + 8
		start += count
	}
	return nil
}

func (writer *pdfExportWriter) writeHorizontalRule(indent float64) {
	writer.addSpacing(6)
	writer.ensureSpace(10)
	writer.pdf.SetFillColor(212, 212, 212)
	writer.pdf.RectFromUpperLeftWithStyle(pdfLeft+indent, writer.y, pdfRight-pdfLeft-indent, 0.5, "F")
	writer.y += 10
}

func (writer *pdfExportWriter) writeTable(node importNode, indent float64) error {
	columnCount := 0
	for _, row := range node.Content {
		if len(row.Content) > columnCount {
			columnCount = len(row.Content)
		}
	}
	if columnCount == 0 {
		return nil
	}
	cellWidth := (pdfRight - pdfLeft - indent) / float64(columnCount)
	for rowIndex, row := range node.Content {
		linesByCell := make([][]string, len(row.Content))
		maxLines := 1
		for cellIndex, cell := range row.Content {
			style := gopdf.Regular
			if rowIndex == 0 || cell.Type == "tableHeader" {
				style = gopdf.Bold
			}
			if err := writer.pdf.SetFontWithStyle("Inter", style, 9); err != nil {
				return err
			}
			if strings.TrimSpace(pdfNodeText(cell)) == "" {
				linesByCell[cellIndex] = []string{""}
				continue
			}
			lines, err := writer.pdf.SplitTextWithWordWrap(pdfNodeText(cell), cellWidth-8)
			if err != nil {
				return err
			}
			if len(lines) == 0 {
				lines = []string{""}
			}
			linesByCell[cellIndex] = lines
			if len(lines) > maxLines {
				maxLines = len(lines)
			}
		}
		rowHeight := float64(maxLines)*12 + 8
		writer.ensureSpace(rowHeight)
		y := writer.y
		for cellIndex, cell := range row.Content {
			x := pdfLeft + indent + float64(cellIndex)*cellWidth
			if rowIndex == 0 || cell.Type == "tableHeader" {
				writer.pdf.SetFillColor(245, 245, 245)
				writer.pdf.RectFromUpperLeftWithStyle(x, y, cellWidth, rowHeight, "F")
			}
			writer.pdf.SetStrokeColor(212, 212, 212)
			writer.pdf.SetLineWidth(0.5)
			writer.pdf.RectFromUpperLeftWithStyle(x, y, cellWidth, rowHeight, "D")
			style := gopdf.Regular
			if rowIndex == 0 || cell.Type == "tableHeader" {
				style = gopdf.Bold
			}
			if err := writer.pdf.SetFontWithStyle("Inter", style, 9); err != nil {
				return err
			}
			alignment := pdfCellAlignment(cell)
			for lineIndex, line := range linesByCell[cellIndex] {
				if strings.TrimSpace(line) == "" {
					continue
				}
				lineWidth, err := writer.pdf.MeasureTextWidth(line)
				if err != nil {
					return err
				}
				textX := x + 4
				switch alignment {
				case "center":
					textX = x + (cellWidth-lineWidth)/2
				case "right":
					textX = x + cellWidth - lineWidth - 4
				}
				writer.pdf.SetXY(textX, y+12+float64(lineIndex)*12)
				if err := writer.pdf.Text(line); err != nil {
					return err
				}
			}
		}
		writer.y = y + rowHeight
	}
	writer.addSpacing(8)
	return nil
}

func (writer *pdfExportWriter) ensureSpace(height float64) {
	if writer.y+height > pdfBottom {
		writer.newPage()
	}
}

func (writer *pdfExportWriter) newPage() {
	writer.pdf.AddPage()
	writer.y = pdfTop
}

func (writer *pdfExportWriter) addSpacing(spacing float64) {
	if writer.y+spacing <= pdfBottom {
		writer.y += spacing
	}
}

func pdfNodeText(node importNode) string {
	if node.Type == "text" {
		return node.Text
	}
	if node.Type == "hardBreak" {
		return "\n"
	}
	var result strings.Builder
	for index, child := range node.Content {
		if index > 0 && pdfBlockNode(node.Type) {
			result.WriteString(" ")
		}
		result.WriteString(pdfNodeText(child))
	}
	return result.String()
}

func pdfBlockNode(nodeType string) bool {
	switch nodeType {
	case "paragraph", "heading", "listItem", "tableCell", "tableHeader", "blockquote", "bulletList", "orderedList", "table", "tableRow":
		return true
	default:
		return false
	}
}

func pdfCellAlignment(cell importNode) string {
	for _, child := range cell.Content {
		if alignment := importNodeAlignment(child); alignment != "" {
			return alignment
		}
	}
	return ""
}

func pdfRegularStyle(node importNode) int {
	style := 0
	for _, child := range node.Content {
		for _, mark := range child.Marks {
			switch mark.Type {
			case "bold":
				style |= gopdf.Bold
			case "italic":
				style |= gopdf.Italic
			case "underline":
				style |= gopdf.Underline
			}
		}
		style |= pdfRegularStyle(child)
	}
	return style
}
