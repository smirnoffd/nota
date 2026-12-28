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

	files := make(map[string][]byte)
	addFile := func(name, content string) {
		files[name] = []byte(content)
	}
	addFile("[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Default Extension="ttf" ContentType="application/x-font-ttf"/><Default Extension="txt" ContentType="text/plain"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/><Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/><Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/><Override PartName="/word/fontTable.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.fontTable+xml"/></Types>`)
	addFile("_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`)
	addFile("word/document.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`+body.String()+`</w:body></w:document>`)
	addFile("word/styles.xml", docxStylesXML)
	addFile("word/numbering.xml", docxNumberingXML)
	addFile("word/fontTable.xml", docxFontTableXML)
	addFile("word/_rels/document.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering" Target="numbering.xml"/><Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/fontTable" Target="fontTable.xml"/></Relationships>`)
	addFile("word/_rels/fontTable.xml.rels", docxFontTableRelsXML)

	fontFiles := map[string]string{
		"word/fonts/Inter-Regular.ttf":        "assets/Inter-Regular.ttf",
		"word/fonts/Inter-Bold.ttf":           "assets/Inter-Bold.ttf",
		"word/fonts/Inter-Italic.ttf":         "assets/Inter-Italic.ttf",
		"word/fonts/Inter-BoldItalic.ttf":     "assets/Inter-BoldItalic.ttf",
		"word/fonts/NotoSansMono-Regular.ttf": "assets/NotoSansMono-Regular.ttf",
		"word/fonts/Inter-LICENSE.txt":        "assets/Inter-LICENSE.txt",
		"word/fonts/Noto-LICENSE.txt":         "assets/Noto-LICENSE.txt",
	}
	for name, path := range fontFiles {
		data, err := exportFontFiles.ReadFile(path)
		if err != nil {
			return nil, err
		}
		files[name] = data
	}

	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := entry.Write(content); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

const docxNumberingXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:numbering xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:abstractNum w:abstractNumId="0"><w:multiLevelType w:val="singleLevel"/><w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="bullet"/><w:lvlText w:val="•"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="360" w:hanging="360"/></w:pPr></w:lvl></w:abstractNum><w:abstractNum w:abstractNumId="1"><w:multiLevelType w:val="singleLevel"/><w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1."/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="360" w:hanging="360"/></w:pPr></w:lvl></w:abstractNum><w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num><w:num w:numId="2"><w:abstractNumId w:val="1"/></w:num></w:numbering>`

const docxStylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Inter" w:hAnsi="Inter" w:eastAsia="Inter" w:cs="Inter"/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:spacing w:after="160" w:line="276" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults><w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:qFormat/><w:pPr><w:spacing w:after="160" w:line="276" w:lineRule="auto"/></w:pPr><w:rPr><w:rFonts w:ascii="Inter" w:hAnsi="Inter" w:eastAsia="Inter" w:cs="Inter"/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:keepLines/><w:spacing w:before="360" w:after="200" w:line="360" w:lineRule="auto"/><w:outlineLvl w:val="0"/></w:pPr><w:rPr><w:rFonts w:ascii="Inter" w:hAnsi="Inter" w:eastAsia="Inter" w:cs="Inter"/><w:b/><w:color w:val="242424"/><w:sz w:val="40"/><w:szCs w:val="40"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:keepLines/><w:spacing w:before="320" w:after="160" w:line="340" w:lineRule="auto"/><w:outlineLvl w:val="1"/></w:pPr><w:rPr><w:rFonts w:ascii="Inter" w:hAnsi="Inter" w:eastAsia="Inter" w:cs="Inter"/><w:b/><w:color w:val="242424"/><w:sz w:val="32"/><w:szCs w:val="32"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="Heading3"><w:name w:val="heading 3"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:keepLines/><w:spacing w:before="240" w:after="120" w:line="320" w:lineRule="auto"/><w:outlineLvl w:val="2"/></w:pPr><w:rPr><w:rFonts w:ascii="Inter" w:hAnsi="Inter" w:eastAsia="Inter" w:cs="Inter"/><w:b/><w:color w:val="242424"/><w:sz w:val="28"/><w:szCs w:val="28"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="CodeBlock"><w:name w:val="Code Block"/><w:basedOn w:val="Normal"/><w:qFormat/><w:pPr><w:pBdr><w:top w:val="single" w:sz="4" w:space="4" w:color="D4D4D4"/><w:left w:val="single" w:sz="4" w:space="4" w:color="D4D4D4"/><w:bottom w:val="single" w:sz="4" w:space="4" w:color="D4D4D4"/><w:right w:val="single" w:sz="4" w:space="4" w:color="D4D4D4"/></w:pBdr><w:shd w:val="clear" w:color="auto" w:fill="F3F4F6"/><w:spacing w:before="120" w:after="180" w:line="240" w:lineRule="auto"/><w:ind w:left="160" w:right="160"/></w:pPr><w:rPr><w:rFonts w:ascii="Noto Sans Mono" w:hAnsi="Noto Sans Mono" w:eastAsia="Noto Sans Mono" w:cs="Noto Sans Mono"/><w:color w:val="374151"/><w:sz w:val="18"/><w:szCs w:val="18"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="Quote"><w:name w:val="Quote"/><w:basedOn w:val="Normal"/><w:qFormat/><w:pPr><w:pBdr><w:left w:val="single" w:sz="12" w:space="8" w:color="A3A3A3"/></w:pBdr><w:spacing w:before="120" w:after="160" w:line="276" w:lineRule="auto"/><w:ind w:left="360"/></w:pPr><w:rPr><w:i/><w:color w:val="525252"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="ListParagraph"><w:name w:val="List Paragraph"/><w:basedOn w:val="Normal"/><w:qFormat/><w:pPr><w:spacing w:after="80" w:line="260" w:lineRule="auto"/><w:ind w:left="360" w:hanging="360"/></w:pPr><w:rPr><w:rFonts w:ascii="Inter" w:hAnsi="Inter" w:eastAsia="Inter" w:cs="Inter"/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:style><w:style w:type="character" w:styleId="Code"><w:name w:val="Code"/><w:rPr><w:rFonts w:ascii="Noto Sans Mono" w:hAnsi="Noto Sans Mono" w:eastAsia="Noto Sans Mono" w:cs="Noto Sans Mono"/><w:sz w:val="20"/><w:szCs w:val="20"/><w:shd w:val="clear" w:color="auto" w:fill="F3F4F6"/></w:rPr></w:style></w:styles>`

const docxFontTableXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:fonts xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><w:font w:name="Inter"><w:embedRegular r:id="rId1"/><w:embedBold r:id="rId2"/><w:embedItalic r:id="rId3"/><w:embedBoldItalic r:id="rId4"/></w:font><w:font w:name="Noto Sans Mono"><w:embedRegular r:id="rId5"/></w:font></w:fonts>`

const docxFontTableRelsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/font" Target="fonts/Inter-Regular.ttf"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/font" Target="fonts/Inter-Bold.ttf"/><Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/font" Target="fonts/Inter-Italic.ttf"/><Relationship Id="rId4" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/font" Target="fonts/Inter-BoldItalic.ttf"/><Relationship Id="rId5" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/font" Target="fonts/NotoSansMono-Regular.ttf"/></Relationships>`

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
		return `<w:p><w:pPr><w:pBdr><w:bottom w:val="single" w:sz="6" w:space="1" w:color="D4D4D4"/></w:pBdr><w:spacing w:before="120" w:after="120"/></w:pPr></w:p>`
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
		properties += `<w:keepNext/><w:keepLines/>`
	} else if numberID > 0 {
		properties += `<w:pStyle w:val="ListParagraph"/>`
	} else if indented {
		properties += `<w:pStyle w:val="Quote"/>`
	} else {
		properties += `<w:pStyle w:val="Normal"/>`
	}
	if numberID > 0 {
		properties += fmt.Sprintf(`<w:numPr><w:ilvl w:val="0"/><w:numId w:val="%d"/></w:numPr>`, numberID)
	}
	if alignment := docxAlignment(importNodeAlignment(node)); alignment != "" {
		properties += fmt.Sprintf(`<w:jc w:val="%s"/>`, alignment)
	}
	if properties != "" {
		properties = "<w:pPr>" + properties + "</w:pPr>"
	}
	return "<w:p>" + properties + docxRuns(node.Content) + "</w:p>"
}

func docxList(node importNode, numberID int) string {
	return docxListLevel(node, numberID, 0)
}

func docxListLevel(node importNode, numberID, level int) string {
	var result strings.Builder
	for _, item := range node.Content {
		for _, child := range item.Content {
			switch child.Type {
			case "bulletList":
				result.WriteString(docxListLevel(child, 1, level+1))
			case "orderedList":
				result.WriteString(docxListLevel(child, 2, level+1))
			case "paragraph", "heading":
				result.WriteString(docxListItemParagraph(child, numberID, level))
			default:
				result.WriteString(docxBlock(child, numberID, false))
			}
		}
	}
	return result.String()
}

func docxListItemParagraph(node importNode, numberID, level int) string {
	properties := `<w:pStyle w:val="ListParagraph"/>` + fmt.Sprintf(`<w:numPr><w:ilvl w:val="%d"/><w:numId w:val="%d"/></w:numPr>`, level, numberID) + fmt.Sprintf(`<w:ind w:left="%d" w:hanging="360"/>`, (level+1)*360)
	return "<w:p><w:pPr>" + properties + "</w:pPr>" + docxRuns(node.Content) + "</w:p>"
}

func docxRuns(nodes []importNode) string {
	var result strings.Builder
	for _, node := range nodes {
		switch node.Type {
		case "text":
			properties := docxRunProperties(node.Marks)
			result.WriteString("<w:r>" + properties + `<w:t xml:space="preserve">` + docxEscape(node.Text) + `</w:t></w:r>`)
		case "hardBreak":
			result.WriteString(`<w:r><w:br/></w:r>`)
		default:
			result.WriteString(docxRuns(node.Content))
		}
	}
	return result.String()
}

func docxRunProperties(marks []importMark) string {
	bold := false
	italic := false
	strike := false
	underline := false
	hasCode := false
	for _, mark := range marks {
		switch mark.Type {
		case "bold":
			bold = true
		case "italic":
			italic = true
		case "strike":
			strike = true
		case "underline":
			underline = true
		case "code":
			hasCode = true
		}
	}
	properties := ""
	if hasCode {
		properties += `<w:rFonts w:ascii="Noto Sans Mono" w:hAnsi="Noto Sans Mono" w:eastAsia="Noto Sans Mono" w:cs="Noto Sans Mono"/>`
	}
	if bold {
		properties += `<w:b/>`
	}
	if italic {
		properties += `<w:i/>`
	}
	if strike {
		properties += `<w:strike/>`
	}
	if hasCode {
		properties += `<w:sz w:val="20"/><w:szCs w:val="20"/>`
	}
	if underline {
		properties += `<w:u w:val="single"/>`
	}
	if hasCode {
		properties += `<w:shd w:val="clear" w:color="auto" w:fill="F3F4F6"/>`
	}
	if properties != "" {
		properties = "<w:rPr>" + properties + "</w:rPr>"
	}
	return properties
}

func docxCodeBlock(node importNode) string {
	text := importNodeText(node)
	var result strings.Builder
	result.WriteString(`<w:p><w:pPr><w:pStyle w:val="CodeBlock"/></w:pPr>`)
	for index, line := range strings.Split(text, "\n") {
		if index > 0 {
			result.WriteString(`<w:r><w:br/></w:r>`)
		}
		result.WriteString(`<w:r><w:rPr><w:rFonts w:ascii="Noto Sans Mono" w:hAnsi="Noto Sans Mono" w:eastAsia="Noto Sans Mono" w:cs="Noto Sans Mono"/><w:sz w:val="18"/><w:szCs w:val="18"/></w:rPr><w:t xml:space="preserve">` + docxEscape(line) + `</w:t></w:r>`)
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
			result.WriteString(fmt.Sprintf(`<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>`, width))
			if rowIndex == 0 || cell.Type == "tableHeader" {
				result.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="F5F5F5"/>`)
			}
			result.WriteString(`<w:vAlign w:val="top"/></w:tcPr>`)
			if len(cell.Content) == 0 {
				result.WriteString(`<w:p/>`)
			} else {
				for _, child := range cell.Content {
					result.WriteString(docxCellBlock(child))
				}
			}
			result.WriteString(`</w:tc>`)
		}
		result.WriteString(`</w:tr>`)
	}
	result.WriteString(`</w:tbl>`)
	return result.String()
}

func docxCellBlock(node importNode) string {
	if node.Type == "paragraph" {
		return `<w:p><w:pPr><w:pStyle w:val="Normal"/><w:spacing w:after="0" w:line="240" w:lineRule="auto"/></w:pPr>` + docxRuns(node.Content) + `</w:p>`
	}
	return docxBlock(node, 0, false)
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
