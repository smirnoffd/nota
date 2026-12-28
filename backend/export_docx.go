package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

func exportDOCX(document importDoc) ([]byte, error) {
	var body strings.Builder
	for _, node := range document.Content {
		body.WriteString(docxBlock(node, 0, false))
	}
	body.WriteString(`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1134" w:right="1134" w:bottom="1134" w:left="1134"/></w:sectPr>`)
	files := map[string]string{
		"[Content_Types].xml":          `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/><Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/><Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/></Types>`,
		"_rels/.rels":                  `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`,
		"word/document.xml":            `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` + body.String() + `</w:body></w:document>`,
		"word/styles.xml":              `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="0"/></w:pPr><w:rPr><w:b/><w:sz w:val="32"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="1"/></w:pPr><w:rPr><w:b/><w:sz w:val="28"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="Heading3"><w:name w:val="heading 3"/><w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="2"/></w:pPr><w:rPr><w:b/><w:sz w:val="24"/></w:rPr></w:style></w:styles>`,
		"word/numbering.xml":           docxNumberingXML,
		"word/_rels/document.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering" Target="numbering.xml"/></Relationships>`,
	}
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

const docxNumberingXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:numbering xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:abstractNum w:abstractNumId="0"><w:multiLevelType w:val="singleLevel"/><w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="bullet"/><w:lvlText w:val="•"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="360" w:hanging="360"/></w:pPr></w:lvl></w:abstractNum><w:abstractNum w:abstractNumId="1"><w:multiLevelType w:val="singleLevel"/><w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1."/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="360" w:hanging="360"/></w:pPr></w:lvl></w:abstractNum><w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num><w:num w:numId="2"><w:abstractNumId w:val="1"/></w:num></w:numbering>`

func docxBlock(node importNode, numberID int, indented bool) string {
	switch node.Type {
	case "paragraph", "heading":
		return docxParagraph(node, numberID, indented)
	case "bulletList":
		return docxList(node, 1)
	case "orderedList":
		return docxList(node, 2)
	case "codeBlock":
		return docxCodeBlock(node)
	case "blockquote":
		var result strings.Builder
		for _, child := range node.Content {
			result.WriteString(docxBlock(child, 0, true))
		}
		return result.String()
	case "horizontalRule":
		return `<w:p><w:pPr><w:pBdr><w:bottom w:val="single" w:sz="6" w:space="1" w:color="D4D4D4"/></w:pBdr></w:pPr></w:p>`
	case "table":
		return docxTable(node)
	default:
		var result strings.Builder
		for _, child := range node.Content {
			result.WriteString(docxBlock(child, numberID, indented))
		}
		return result.String()
	}
}

func docxParagraph(node importNode, numberID int, indented bool) string {
	properties := ""
	if node.Type == "heading" {
		properties += fmt.Sprintf(`<w:pStyle w:val="Heading%d"/>`, importNodeLevel(node))
	}
	if alignment := docxAlignment(importNodeAlignment(node)); alignment != "" {
		properties += fmt.Sprintf(`<w:jc w:val="%s"/>`, alignment)
	}
	if numberID > 0 {
		properties += fmt.Sprintf(`<w:numPr><w:ilvl w:val="0"/><w:numId w:val="%d"/></w:numPr>`, numberID)
	}
	if indented {
		properties += `<w:ind w:left="360"/>`
	}
	if properties != "" {
		properties = "<w:pPr>" + properties + "</w:pPr>"
	}
	return "<w:p>" + properties + docxRuns(node.Content) + "</w:p>"
}

func docxList(node importNode, numberID int) string {
	var result strings.Builder
	for _, item := range node.Content {
		for _, child := range item.Content {
			if child.Type == "bulletList" || child.Type == "orderedList" {
				result.WriteString(docxBlock(child, 0, false))
			} else {
				result.WriteString(docxParagraph(child, numberID, false))
			}
		}
	}
	return result.String()
}

func docxRuns(nodes []importNode) string {
	var result strings.Builder
	for _, node := range nodes {
		switch node.Type {
		case "text":
			properties := ""
			for _, mark := range node.Marks {
				switch mark.Type {
				case "bold":
					properties += `<w:b/>`
				case "italic":
					properties += `<w:i/>`
				case "underline":
					properties += `<w:u w:val="single"/>`
				case "strike":
					properties += `<w:strike/>`
				}
			}
			if properties != "" {
				properties = "<w:rPr>" + properties + "</w:rPr>"
			}
			result.WriteString("<w:r>" + properties + `<w:t xml:space="preserve">` + docxEscape(node.Text) + `</w:t></w:r>`)
		case "hardBreak":
			result.WriteString(`<w:r><w:br/></w:r>`)
		default:
			result.WriteString(docxRuns(node.Content))
		}
	}
	return result.String()
}

func docxCodeBlock(node importNode) string {
	text := importNodeText(node)
	var result strings.Builder
	result.WriteString(`<w:p><w:pPr><w:shd w:val="clear" w:color="auto" w:fill="F5F5F5"/></w:pPr>`)
	for index, line := range strings.Split(text, "\n") {
		if index > 0 {
			result.WriteString(`<w:r><w:br/></w:r>`)
		}
		result.WriteString(`<w:r><w:rPr><w:rFonts w:ascii="Courier New" w:hAnsi="Courier New"/></w:rPr><w:t xml:space="preserve">` + docxEscape(line) + `</w:t></w:r>`)
	}
	result.WriteString(`</w:p>`)
	return result.String()
}

func docxTable(node importNode) string {
	columnCount := 0
	for _, row := range node.Content {
		if len(row.Content) > columnCount {
			columnCount = len(row.Content)
		}
	}
	if columnCount == 0 {
		return ""
	}
	const tableWidth = 9000
	cellWidth := tableWidth / columnCount
	var result strings.Builder
	result.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="9000" w:type="dxa"/><w:tblLayout w:type="fixed"/><w:tblBorders><w:top w:val="single" w:sz="4" w:color="D4D4D4"/><w:left w:val="single" w:sz="4" w:color="D4D4D4"/><w:bottom w:val="single" w:sz="4" w:color="D4D4D4"/><w:right w:val="single" w:sz="4" w:color="D4D4D4"/><w:insideH w:val="single" w:sz="4" w:color="D4D4D4"/><w:insideV w:val="single" w:sz="4" w:color="D4D4D4"/></w:tblBorders></w:tblPr><w:tblGrid>`)
	for column := 0; column < columnCount; column++ {
		width := cellWidth
		if column == columnCount-1 {
			width = tableWidth - cellWidth*(columnCount-1)
		}
		result.WriteString(fmt.Sprintf(`<w:gridCol w:w="%d"/>`, width))
	}
	result.WriteString(`</w:tblGrid>`)
	for rowIndex, row := range node.Content {
		result.WriteString(`<w:tr>`)
		if rowIndex == 0 {
			result.WriteString(`<w:trPr><w:tblHeader/></w:trPr>`)
		}
		for cellIndex, cell := range row.Content {
			width := cellWidth
			if cellIndex == columnCount-1 {
				width = tableWidth - cellWidth*(columnCount-1)
			}
			result.WriteString(fmt.Sprintf(`<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/><w:vAlign w:val="top"/>`, width))
			if rowIndex == 0 || cell.Type == "tableHeader" {
				result.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="F5F5F5"/>`)
			}
			result.WriteString(`</w:tcPr>`)
			if len(cell.Content) == 0 {
				result.WriteString(`<w:p/>`)
			} else {
				for _, child := range cell.Content {
					result.WriteString(docxBlock(child, 0, false))
				}
			}
			result.WriteString(`</w:tc>`)
		}
		result.WriteString(`</w:tr>`)
	}
	result.WriteString(`</w:tbl>`)
	return result.String()
}

func docxAlignment(alignment string) string {
	switch alignment {
	case "center", "right":
		return alignment
	case "justify":
		return "both"
	default:
		return ""
	}
}

func docxEscape(value string) string {
	var result bytes.Buffer
	if err := xml.EscapeText(&result, []byte(value)); err != nil {
		return value
	}
	return result.String()
}
