package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"mime"
	"net/http"
	"strings"
)

func (s *server) exportPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePageID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page id")
		return
	}
	item, err := s.loadPage(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load page")
		return
	}
	if item.IsFolder {
		writeError(w, http.StatusBadRequest, "folders cannot be exported")
		return
	}
	var document importDoc
	if err := json.Unmarshal(item.Content, &document); err != nil {
		writeError(w, http.StatusBadRequest, "invalid page content")
		return
	}

	format := strings.ToLower(r.URL.Query().Get("format"))
	var data []byte
	var contentType, extension string
	switch format {
	case "docx":
		data, err = exportDOCX(document)
		contentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
		extension = ".docx"
	case "pdf":
		data, err = exportPDF(document, item.Title)
		contentType = "application/pdf"
		extension = ".pdf"
	case "md", "markdown":
		data = []byte(exportMarkdown(document))
		contentType = "text/markdown; charset=utf-8"
		extension = ".md"
	default:
		writeError(w, http.StatusBadRequest, "format must be docx, pdf or md")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.info("document exported", "page_id", id, "format", format)
	filename := exportFilename(item.Title, extension)
	disposition := exportContentDisposition(filename)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func exportFilename(title, extension string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "document"
	}
	title = strings.Map(func(value rune) rune {
		if value == '/' || value == '\\' || value == ':' || value == '*' || value == '?' || value == '"' || value == '<' || value == '>' || value == '|' || value < 0x20 || value == 0x7f {
			return '-'
		}
		return value
	}, title)
	title = strings.Trim(title, " .")
	if title == "" {
		title = "document"
	}
	return title + extension
}

func exportASCIIFilename(filename string) string {
	extension := ""
	base := filename
	if index := strings.LastIndex(filename, "."); index >= 0 {
		extension = filename[index:]
		base = filename[:index]
	}
	base = strings.Map(func(value rune) rune {
		if value < 0x20 || value > 0x7e || value == '/' || value == '\\' || value == ':' || value == '*' || value == '?' || value == '"' || value == '<' || value == '>' || value == '|' {
			return '-'
		}
		return value
	}, base)
	base = strings.Trim(base, " .-")
	if base == "" {
		base = "document"
	}
	return base + extension
}

func exportContentDisposition(filename string) string {
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": filename})
	if disposition == "" {
		return "attachment"
	}
	if strings.Contains(disposition, "filename*=") {
		return fmt.Sprintf(`attachment; filename="%s"; %s`, exportASCIIFilename(filename), strings.TrimPrefix(disposition, "attachment; "))
	}
	return disposition
}

func exportMarkdown(document importDoc) string {
	blocks := make([]string, 0)
	for _, node := range document.Content {
		if block := markdownBlock(node); block != "" {
			blocks = append(blocks, block)
		}
	}
	if len(blocks) == 0 {
		return "\n"
	}
	return strings.Join(blocks, "\n\n") + "\n"
}

func markdownBlock(node importNode) string {
	switch node.Type {
	case "paragraph":
		text := markdownInline(node.Content)
		if alignment := importNodeAlignment(node); alignment != "" && alignment != "left" {
			return fmt.Sprintf("<p align=\"%s\">%s</p>", alignment, text)
		}
		return text
	case "heading":
		level := importNodeLevel(node)
		text := markdownInline(node.Content)
		if alignment := importNodeAlignment(node); alignment != "" && alignment != "left" {
			return fmt.Sprintf("<h%d align=\"%s\">%s</h%d>", level, alignment, text, level)
		}
		return strings.Repeat("#", level) + " " + text
	case "bulletList":
		return markdownList(node, false)
	case "orderedList":
		return markdownList(node, true)
	case "codeBlock":
		return markdownCodeBlock(importNodeText(node))
	case "blockquote":
		text := exportMarkdown(importDoc{Type: "doc", Content: node.Content})
		lines := strings.Split(strings.TrimSpace(text), "\n")
		for index := range lines {
			lines[index] = "> " + lines[index]
		}
		return strings.Join(lines, "\n")
	case "horizontalRule":
		return "---"
	case "table":
		return markdownTable(node)
	default:
		return markdownInline(node.Content)
	}
}

func markdownInline(nodes []importNode) string {
	var result strings.Builder
	for _, node := range nodes {
		switch node.Type {
		case "text":
			result.WriteString(markdownMarkedText(node.Text, node.Marks))
		case "hardBreak":
			result.WriteString("<br>")
		default:
			result.WriteString(markdownInline(node.Content))
		}
	}
	return result.String()
}

func markdownMarkedText(text string, marks []importMark) string {
	hasCode := false
	for _, mark := range marks {
		if mark.Type == "code" {
			hasCode = true
			break
		}
	}
	escaped := escapeMarkdownText(text)
	if hasCode {
		escaped = "<code>" + html.EscapeString(text) + "</code>"
	}
	for _, mark := range marks {
		switch mark.Type {
		case "bold":
			escaped = "**" + escaped + "**"
		case "italic":
			escaped = "*" + escaped + "*"
		case "strike":
			escaped = "~~" + escaped + "~~"
		case "underline":
			escaped = "<u>" + escaped + "</u>"
		}
	}
	return escaped
}

func escapeMarkdownText(text string) string {
	var result strings.Builder
	for _, r := range text {
		switch r {
		case '&':
			result.WriteString("&amp;")
		case '<':
			result.WriteString("&lt;")
		case '>':
			result.WriteString("&gt;")
		case 34:
			result.WriteString("&quot;")
		case 39:
			result.WriteString("&#39;")
		case '\\', '`', '*', '_', '[', ']', '{', '}', '(', ')', '#', '+', '-', '.', '!', '|', '~':
			result.WriteRune('\\')
			result.WriteRune(r)
		default:
			result.WriteRune(r)
		}
	}
	return result.String()
}

func markdownCodeBlock(text string) string {
	longest := 0
	current := 0
	for _, r := range text {
		if r == '`' {
			current++
			if current > longest {
				longest = current
			}
		} else {
			current = 0
		}
	}
	if longest > 20 {
		return "<pre><code>" + html.EscapeString(text) + "</code></pre>"
	}
	fence := strings.Repeat("`", longest+3)
	return fence + "\n" + text + "\n" + fence
}

func markdownList(node importNode, ordered bool) string {
	lines := make([]string, 0)
	for index, item := range node.Content {
		prefix := "- "
		if ordered {
			prefix = fmt.Sprintf("%d. ", index+1)
		}
		lines = append(lines, prefix+markdownInline(item.Content))
	}
	return strings.Join(lines, "\n")
}

func markdownTable(node importNode) string {
	rows := make([][]string, 0)
	for _, row := range node.Content {
		cells := make([]string, 0)
		for _, cell := range row.Content {
			text := markdownInline(cell.Content)
			text = strings.ReplaceAll(text, "\n", " ")
			cells = append(cells, text)
		}
		if len(cells) > 0 {
			rows = append(rows, cells)
		}
	}
	if len(rows) == 0 {
		return ""
	}
	lines := []string{"| " + strings.Join(rows[0], " | ") + " |", "| " + strings.TrimSuffix(strings.Repeat("--- | ", len(rows[0])), " ")}
	for _, row := range rows[1:] {
		lines = append(lines, "| "+strings.Join(row, " | ")+" |")
	}
	return strings.Join(lines, "\n")
}

func importNodeAlignment(node importNode) string {
	if node.Attrs == nil {
		return ""
	}
	alignment, _ := node.Attrs["textAlign"].(string)
	switch alignment {
	case "left", "center", "right", "justify":
		return alignment
	default:
		return ""
	}
}

func importNodeLevel(node importNode) int {
	if node.Attrs == nil {
		return 1
	}
	level := 1
	switch value := node.Attrs["level"].(type) {
	case float64:
		level = int(value)
	case int:
		level = value
	}
	if level < 1 {
		return 1
	}
	if level > 3 {
		return 3
	}
	return level
}

func importNodeText(node importNode) string {
	if node.Type == "text" {
		return node.Text
	}
	if node.Type == "hardBreak" {
		return "\n"
	}
	var result strings.Builder
	for _, child := range node.Content {
		result.WriteString(importNodeText(child))
	}
	return result.String()
}
