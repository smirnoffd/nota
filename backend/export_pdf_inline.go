package main

import (
	"unicode"

	"github.com/signintech/gopdf"
)

type pdfInlinePart struct {
	text   string
	family string
	style  int
	size   float64
	code   bool
}

type pdfInlineToken struct {
	parts   []pdfInlinePart
	space   bool
	newline bool
}

type pdfInlineLine struct {
	tokens []pdfInlineToken
	width  float64
	size   float64
}

func (writer *pdfExportWriter) writeInlineParagraph(node importNode, indent float64, heading bool, prefix string) error {
	size := pdfBodySize
	if heading {
		switch importNodeLevel(node) {
		case 1:
			size = 20
		case 2:
			size = 16
		default:
			size = 14
		}
	}
	parts := pdfInlineParts(node, heading, size)
	if prefix != "" {
		parts = append([]pdfInlinePart{{text: prefix, family: "Inter", size: pdfBodySize}}, parts...)
	}
	tokens := pdfInlineTokens(parts)
	lines, err := writer.layoutInline(tokens, pdfRight-pdfLeft-indent, size)
	if err != nil {
		return err
	}
	for _, line := range lines {
		if err := writer.writeInlineLine(line, importNodeAlignment(node), indent); err != nil {
			return err
		}
	}
	return nil
}

func pdfInlineParts(node importNode, heading bool, size float64) []pdfInlinePart {
	parts := make([]pdfInlinePart, 0)
	var walk func(importNode)
	walk = func(current importNode) {
		switch current.Type {
		case "text":
			family := "Inter"
			style := 0
			code := false
			if heading {
				style |= gopdf.Bold
			}
			for _, mark := range current.Marks {
				switch mark.Type {
				case "bold":
					style |= gopdf.Bold
				case "italic":
					style |= gopdf.Italic
				case "underline":
					style |= gopdf.Underline
				case "code":
					family = "NotoSansMono"
					code = true
				}
			}
			partSize := size
			if code {
				family = "NotoSansMono"
				style = gopdf.Regular
				if !heading && partSize > 9.5 {
					partSize = 9.5
				}
			}
			if current.Text != "" {
				parts = append(parts, pdfInlinePart{text: current.Text, family: family, style: style, size: partSize, code: code})
			}
		case "hardBreak":
			parts = append(parts, pdfInlinePart{text: "\n", family: "Inter", size: size})
		default:
			for _, child := range current.Content {
				walk(child)
			}
		}
	}
	walk(node)
	return parts
}

func pdfInlineTokens(parts []pdfInlinePart) []pdfInlineToken {
	tokens := make([]pdfInlineToken, 0)
	word := make([]pdfInlinePart, 0)
	var space *pdfInlinePart
	flushWord := func() {
		if len(word) > 0 {
			tokens = append(tokens, pdfInlineToken{parts: word})
			word = make([]pdfInlinePart, 0)
		}
	}
	flushSpace := func() {
		if space != nil {
			tokens = append(tokens, pdfInlineToken{parts: []pdfInlinePart{*space}, space: true})
			space = nil
		}
	}
	for _, part := range parts {
		for _, value := range part.text {
			if value == '\n' {
				flushWord()
				flushSpace()
				tokens = append(tokens, pdfInlineToken{newline: true})
				continue
			}
			if unicode.IsSpace(value) {
				flushWord()
				if space == nil {
					space = &pdfInlinePart{text: " ", family: part.family, style: part.style, size: part.size, code: part.code}
				}
				continue
			}
			if space != nil {
				flushSpace()
			}
			runePart := pdfInlinePart{text: string(value), family: part.family, style: part.style, size: part.size, code: part.code}
			if len(word) > 0 {
				last := &word[len(word)-1]
				if last.family == runePart.family && last.style == runePart.style && last.size == runePart.size && last.code == runePart.code {
					last.text += runePart.text
					continue
				}
			}
			word = append(word, runePart)
		}
	}
	flushWord()
	flushSpace()
	return tokens
}

func (writer *pdfExportWriter) inlinePartWidth(part pdfInlinePart) (float64, error) {
	if err := writer.pdf.SetFontWithStyle(part.family, part.style, part.size); err != nil {
		return 0, err
	}
	return writer.pdf.MeasureTextWidth(part.text)
}

func (writer *pdfExportWriter) inlineTokenWidth(token pdfInlineToken) (float64, error) {
	width := 0.0
	for _, part := range token.parts {
		partWidth, err := writer.inlinePartWidth(part)
		if err != nil {
			return 0, err
		}
		width += partWidth
	}
	return width, nil
}

func inlineTokenSize(token pdfInlineToken) float64 {
	size := 0.0
	for _, part := range token.parts {
		if part.size > size {
			size = part.size
		}
	}
	return size
}

func (writer *pdfExportWriter) trimInlineLine(line *pdfInlineLine) error {
	for len(line.tokens) > 0 && line.tokens[len(line.tokens)-1].space {
		width, err := writer.inlineTokenWidth(line.tokens[len(line.tokens)-1])
		if err != nil {
			return err
		}
		line.width -= width
		line.tokens = line.tokens[:len(line.tokens)-1]
	}
	if line.width < 0 {
		line.width = 0
	}
	return nil
}

func (writer *pdfExportWriter) finishInlineLine(line *pdfInlineLine, lines *[]pdfInlineLine) error {
	if err := writer.trimInlineLine(line); err != nil {
		return err
	}
	if len(line.tokens) > 0 {
		*lines = append(*lines, *line)
	}
	return nil
}

func (writer *pdfExportWriter) layoutInline(tokens []pdfInlineToken, maxWidth, defaultSize float64) ([]pdfInlineLine, error) {
	lines := make([]pdfInlineLine, 0)
	current := pdfInlineLine{size: defaultSize}
	hasWord := false
	for _, token := range tokens {
		if token.newline {
			if err := writer.trimInlineLine(&current); err != nil {
				return nil, err
			}
			lines = append(lines, current)
			current = pdfInlineLine{size: defaultSize}
			hasWord = false
			continue
		}
		width, err := writer.inlineTokenWidth(token)
		if err != nil {
			return nil, err
		}
		if token.space {
			if !hasWord || len(current.tokens) == 0 || current.tokens[len(current.tokens)-1].space {
				continue
			}
			current.tokens = append(current.tokens, token)
			current.width += width
			if inlineTokenSize(token) > current.size {
				current.size = inlineTokenSize(token)
			}
			continue
		}
		if hasWord && current.width+width > maxWidth {
			if err := writer.finishInlineLine(&current, &lines); err != nil {
				return nil, err
			}
			current = pdfInlineLine{size: defaultSize}
			hasWord = false
		}
		current.tokens = append(current.tokens, token)
		current.width += width
		if inlineTokenSize(token) > current.size {
			current.size = inlineTokenSize(token)
		}
		hasWord = true
	}
	if err := writer.finishInlineLine(&current, &lines); err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		lines = append(lines, pdfInlineLine{size: defaultSize})
	}
	return lines, nil
}

func (writer *pdfExportWriter) writeInlineLine(line pdfInlineLine, alignment string, indent float64) error {
	if len(line.tokens) == 0 {
		writer.y += line.size * 1.35
		return nil
	}
	writer.ensureSpace(line.size * 1.45)
	x := pdfLeft + indent
	switch alignment {
	case "center":
		x = pdfLeft + indent + (pdfRight-pdfLeft-indent-line.width)/2
	case "right":
		x = pdfRight - line.width
	}
	baseline := writer.y + line.size*1.2
	for _, token := range line.tokens {
		for _, part := range token.parts {
			width, err := writer.inlinePartWidth(part)
			if err != nil {
				return err
			}
			if part.code {
				writer.pdf.SetFillColor(243, 244, 246)
				writer.pdf.RectFromUpperLeftWithStyle(x-1, writer.y-1, width+2, part.size*1.45+2, "F")
			}
			if !token.space && part.text != "" {
				if part.code {
					writer.pdf.SetTextColor(55, 65, 81)
				} else {
					writer.pdf.SetTextColor(35, 35, 35)
				}
				writer.pdf.SetXY(x, baseline)
				if err := writer.pdf.Text(part.text); err != nil {
					return err
				}
			}
			x += width
		}
	}
	writer.pdf.SetTextColor(35, 35, 35)
	writer.y += line.size * 1.45
	return nil
}
