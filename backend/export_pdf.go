package main

import (
	"bytes"
	"embed"
	"fmt"
	"strings"

	"github.com/signintech/gopdf"
)

//go:embed assets/*.ttf
var exportFontFiles embed.FS

const pdfLeft = 50.0
const pdfRight = 545.0
const pdfBottom = 790.0

type pdfExportWriter struct {
	pdf *gopdf.GoPdf
	y   float64
}

func exportPDF(document importDoc) ([]byte, error) {
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{Unit: gopdf.UnitPT, PageSize: *gopdf.PageSizeA4})
	pdf.AddPage()
	pdf.SetMargins(pdfLeft, 50, 50, 50)
	fonts := []struct {
		family string
		file   string
		style  int
	}{
		{"NotoSans", "NotoSans-Regular.ttf", gopdf.Regular},
		{"NotoSans", "NotoSans-Bold.ttf", gopdf.Bold},
		{"NotoSans", "NotoSans-Italic.ttf", gopdf.Italic},
		{"NotoSans", "NotoSans-BoldItalic.ttf", gopdf.Bold | gopdf.Italic},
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
	writer := &pdfExportWriter{pdf: pdf, y: 50}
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
		case "paragraph", "heading":
			size := 11.0
			style := pdfRegularStyle(node)
			if node.Type == "heading" {
				size = 20.0 / float64(importNodeLevel(node))
				if size < 14 {
					size = 14
				}
				style |= gopdf.Bold
			}
			if err := writer.writeText(pdfNodeText(node), "NotoSans", style, size, importNodeAlignment(node), indent); err != nil {
				return err
			}
		case "bulletList", "orderedList":
			for index, item := range node.Content {
				prefix := "• "
				if node.Type == "orderedList" {
					prefix = fmt.Sprintf("%d. ", index+1)
				}
				if err := writer.writeText(prefix+pdfNodeText(item), "NotoSans", pdfRegularStyle(item), 11, "", indent+12); err != nil {
					return err
				}
			}
		case "codeBlock":
			if err := writer.writeCodeBlock(node, indent); err != nil {
				return err
			}
		case "blockquote":
			if err := writer.writeBlocks(node.Content, indent+20); err != nil {
				return err
			}
		case "table":
			if err := writer.writeTable(node, indent); err != nil {
				return err
			}
		case "horizontalRule":
			writer.y += 10
		default:
			if err := writer.writeBlocks(node.Content, indent); err != nil {
				return err
			}
		}
	}
	return nil
}

func (writer *pdfExportWriter) writeText(text, family string, style int, size float64, alignment string, indent float64) error {
	if err := writer.pdf.SetFontWithStyle(family, style, size); err != nil {
		return err
	}
	width := pdfRight - pdfLeft - indent
	for _, rawLine := range strings.Split(text, "\n") {
		if strings.TrimSpace(rawLine) == "" {
			writer.y += size * 1.4
			continue
		}
		lines, err := writer.pdf.SplitTextWithWordWrap(rawLine, width)
		if err != nil {
			return err
		}
		for _, line := range lines {
			if strings.TrimSpace(line) == "" {
				writer.y += size * 1.45
				continue
			}
			writer.ensureSpace(size * 1.45)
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
			writer.y += size * 1.45
		}
	}
	return nil
}

func (writer *pdfExportWriter) writeCodeBlock(node importNode, indent float64) error {
	if err := writer.pdf.SetFontWithStyle("NotoSansMono", gopdf.Regular, 9); err != nil {
		return err
	}
	width := pdfRight - pdfLeft - indent - 16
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
		lines = append(lines, wrapped...)
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	height := float64(len(lines))*12 + 16
	writer.ensureSpace(height + 8)
	x := pdfLeft + indent
	y := writer.y
	writer.pdf.SetFillColor(245, 245, 245)
	writer.pdf.RectFromUpperLeftWithStyle(x, y, width+16, height, "F")
	writer.pdf.SetStrokeColor(212, 212, 212)
	writer.pdf.SetLineWidth(0.5)
	writer.pdf.RectFromUpperLeftWithStyle(x, y, width+16, height, "D")
	writer.pdf.SetTextColor(45, 45, 45)
	for index, line := range lines {
		writer.pdf.SetXY(x+8, y+14+float64(index)*12)
		if strings.TrimSpace(line) == "" {
			continue
		}
		if err := writer.pdf.Text(line); err != nil {
			return err
		}
	}
	writer.pdf.SetTextColor(35, 35, 35)
	writer.y = y + height + 8
	return nil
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
			if err := writer.pdf.SetFontWithStyle("NotoSans", style, 9); err != nil {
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
			if err := writer.pdf.SetFontWithStyle("NotoSans", style, 9); err != nil {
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
	writer.y += 6
	return nil
}

func (writer *pdfExportWriter) ensureSpace(height float64) {
	if writer.y+height > pdfBottom {
		writer.pdf.AddPage()
		writer.y = 50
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
