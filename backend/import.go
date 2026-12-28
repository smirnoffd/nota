package main

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ledongthuc/pdf"
)

const maxImportSize = 25 << 20
const maxDocxXMLSize = 15 << 20

type importMark struct {
	Type  string         `json:"type"`
	Attrs map[string]any `json:"attrs,omitempty"`
}

type importNode struct {
	Type    string         `json:"type"`
	Attrs   map[string]any `json:"attrs,omitempty"`
	Content []importNode   `json:"content,omitempty"`
	Text    string         `json:"text,omitempty"`
	Marks   []importMark   `json:"marks,omitempty"`
}

type importDoc struct {
	Type    string       `json:"type"`
	Content []importNode `json:"content"`
}

type docxNode struct {
	XMLName  xml.Name
	Attrs    []xml.Attr  `xml:",any,attr"`
	Text     string      `xml:",chardata"`
	Children []*docxNode `xml:",any"`
}

func importText(text string, marks ...importMark) importNode {
	return importNode{Type: "text", Text: text, Marks: marks}
}

func importBlock(nodeType string, children ...importNode) importNode {
	return importNode{Type: nodeType, Content: children}
}

func importParagraph(children ...importNode) importNode {
	return importBlock("paragraph", children...)
}

func addImportMark(marks []importMark, markType string) []importMark {
	for _, mark := range marks {
		if mark.Type == markType {
			return marks
		}
	}
	result := append([]importMark{}, marks...)
	return append(result, importMark{Type: markType})
}

func (s *server) importFile(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImportSize+(1<<20))
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid import upload")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "document file is required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxImportSize+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "could not read document")
		return
	}
	if len(data) == 0 {
		writeError(w, http.StatusBadRequest, "document file is empty")
		return
	}
	if len(data) > maxImportSize {
		writeError(w, http.StatusBadRequest, "document exceeds the 25 MB limit")
		return
	}

	var parentID *int64
	if rawParent := r.FormValue("parent_id"); rawParent != "" {
		value, err := strconv.ParseInt(rawParent, 10, 64)
		if err != nil || value <= 0 {
			writeError(w, http.StatusBadRequest, "invalid parent_id")
			return
		}
		parentID = &value
		var exists int
		err = s.db.QueryRowContext(r.Context(), "SELECT 1 FROM pages WHERE id = ? AND deleted_at IS NULL", value).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusBadRequest, "destination folder not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not import document")
			return
		}
	}

	extension := strings.ToLower(filepath.Ext(header.Filename))
	var document importDoc
	switch extension {
	case ".docx":
		document, err = parseDOCX(data)
	case ".pdf":
		document, err = parsePDF(data)
	case ".md", ".markdown", ".html", ".htm":
		document, err = parseMarkdown(data)
	default:
		writeError(w, http.StatusBadRequest, "supported formats: DOCX, PDF, MD, HTML")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	title := strings.TrimSpace(strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename)))
	title, err = normalizeTitle(title)
	if err != nil {
		title = "Импортированный документ"
	}
	content, err := json.Marshal(document)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not prepare imported document")
		return
	}
	result, err := s.db.ExecContext(r.Context(), `INSERT INTO pages(parent_id, title, content, content_text, is_folder, icon_type, icon_value, cover_type, cover_value)
		VALUES (?, ?, ?, ?, 0, 'none', '', 'none', '')`, parentID, title, string(content), extractText(string(content)))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not import document")
		return
	}
	id, err := result.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not import document")
		return
	}
	item, err := s.loadPage(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not import document")
		return
	}
	s.info("document imported", "page_id", id, "filename", filepath.Base(header.Filename), "format", extension)
	writeJSON(w, http.StatusCreated, item)
}

func parseDOCX(data []byte) (importDoc, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return importDoc{}, errors.New("invalid DOCX archive")
	}
	var documentFile *zip.File
	for _, file := range reader.File {
		if file.Name == "word/document.xml" {
			documentFile = file
			break
		}
	}
	if documentFile == nil {
		return importDoc{}, errors.New("DOCX document.xml not found")
	}
	if documentFile.UncompressedSize64 > maxDocxXMLSize {
		return importDoc{}, errors.New("DOCX XML is too large")
	}
	opened, err := documentFile.Open()
	if err != nil {
		return importDoc{}, err
	}
	defer opened.Close()
	xmlData, err := io.ReadAll(io.LimitReader(opened, maxDocxXMLSize+1))
	if err != nil || len(xmlData) > maxDocxXMLSize {
		return importDoc{}, errors.New("could not read DOCX XML")
	}
	var root docxNode
	if err := xml.NewDecoder(bytes.NewReader(xmlData)).Decode(&root); err != nil {
		return importDoc{}, errors.New("invalid DOCX XML")
	}
	body := findDOCXNode(&root, "body")
	if body == nil {
		return importDoc{}, errors.New("DOCX body not found")
	}
	blocks := convertDOCXBlocks(body.Children)
	if len(blocks) == 0 {
		blocks = []importNode{importParagraph()}
	}
	return importDoc{Type: "doc", Content: blocks}, nil
}

func findDOCXNode(node *docxNode, name string) *docxNode {
	if node == nil {
		return nil
	}
	if node.XMLName.Local == name {
		return node
	}
	for _, child := range node.Children {
		if found := findDOCXNode(child, name); found != nil {
			return found
		}
	}
	return nil
}

func docxChild(node *docxNode, name string) *docxNode {
	if node == nil {
		return nil
	}
	for _, child := range node.Children {
		if child.XMLName.Local == name {
			return child
		}
	}
	return nil
}

func docxAttr(node *docxNode, name string) string {
	if node == nil {
		return ""
	}
	for _, attr := range node.Attrs {
		if attr.Name.Local == name {
			return attr.Value
		}
	}
	return ""
}

func convertDOCXBlocks(nodes []*docxNode) []importNode {
	blocks := make([]importNode, 0)
	for index := 0; index < len(nodes); index++ {
		node := nodes[index]
		switch node.XMLName.Local {
		case "p":
			properties := docxChild(node, "pPr")
			if docxChild(properties, "numPr") != nil {
				items := make([]importNode, 0)
				for index < len(nodes) && nodes[index].XMLName.Local == "p" && docxChild(docxChild(nodes[index], "pPr"), "numPr") != nil {
					paragraph := convertDOCXParagraph(nodes[index])
					items = append(items, importBlock("listItem", paragraph))
					index++
				}
				index--
				blocks = append(blocks, importBlock("bulletList", items...))
				continue
			}
			blocks = append(blocks, convertDOCXParagraph(node))
		case "tbl":
			if table := convertDOCXTable(node); table != nil {
				blocks = append(blocks, *table)
			}
		}
	}
	return blocks
}

func convertDOCXParagraph(node *docxNode) importNode {
	properties := docxChild(node, "pPr")
	nodeType := "paragraph"
	style := strings.ToLower(docxAttr(docxChild(properties, "pStyle"), "val"))
	switch {
	case strings.Contains(style, "heading1"), strings.Contains(style, "heading 1"), style == "1", style == "title":
		nodeType = "heading"
	case strings.Contains(style, "heading2"), strings.Contains(style, "heading 2"), style == "2":
		nodeType = "heading"
	case strings.Contains(style, "heading3"), strings.Contains(style, "heading 3"), style == "3":
		nodeType = "heading"
	}
	attrs := make(map[string]any)
	if nodeType == "heading" {
		switch {
		case strings.Contains(style, "heading2"), strings.Contains(style, "heading 2"), style == "2":
			attrs["level"] = 2
		case strings.Contains(style, "heading3"), strings.Contains(style, "heading 3"), style == "3":
			attrs["level"] = 3
		default:
			attrs["level"] = 1
		}
	}
	if alignment := normalizeImportAlignment(docxAttr(docxChild(properties, "jc"), "val")); alignment != "" {
		attrs["textAlign"] = alignment
	}
	result := importBlock(nodeType, convertDOCXRuns(node.Children, nil)...)
	if len(attrs) > 0 {
		result.Attrs = attrs
	}
	return result
}

func convertDOCXRuns(nodes []*docxNode, marks []importMark) []importNode {
	result := make([]importNode, 0)
	for _, node := range nodes {
		switch node.XMLName.Local {
		case "r":
			runMarks := marks
			properties := docxChild(node, "rPr")
			if docxChild(properties, "b") != nil {
				runMarks = addImportMark(runMarks, "bold")
			}
			if docxChild(properties, "i") != nil {
				runMarks = addImportMark(runMarks, "italic")
			}
			if docxChild(properties, "u") != nil {
				runMarks = addImportMark(runMarks, "underline")
			}
			if docxChild(properties, "strike") != nil {
				runMarks = addImportMark(runMarks, "strike")
			}
			for _, child := range node.Children {
				switch child.XMLName.Local {
				case "t":
					if child.Text != "" {
						result = append(result, importText(child.Text, runMarks...))
					}
				case "tab":
					result = append(result, importText("\t", runMarks...))
				case "br", "cr":
					result = append(result, importBlock("hardBreak"))
				}
			}
		case "hyperlink", "smartTag", "sdt", "ins":
			result = append(result, convertDOCXRuns(node.Children, marks)...)
		}
	}
	return result
}

func convertDOCXTable(node *docxNode) *importNode {
	rows := make([]importNode, 0)
	rowIndex := 0
	for _, row := range node.Children {
		if row.XMLName.Local != "tr" {
			continue
		}
		cells := make([]importNode, 0)
		for _, cell := range row.Children {
			if cell.XMLName.Local != "tc" {
				continue
			}
			content := make([]importNode, 0)
			for _, paragraph := range cell.Children {
				if paragraph.XMLName.Local == "p" {
					content = append(content, convertDOCXParagraph(paragraph))
				}
			}
			if len(content) == 0 {
				content = []importNode{importParagraph()}
			}
			cellType := "tableCell"
			if rowIndex == 0 && docxChild(docxChild(row, "trPr"), "tblHeader") != nil {
				cellType = "tableHeader"
			}
			cells = append(cells, importBlock(cellType, content...))
		}
		if len(cells) > 0 {
			rows = append(rows, importBlock("tableRow", cells...))
			rowIndex++
		}
	}
	if len(rows) == 0 {
		return nil
	}
	result := importBlock("table", rows...)
	return &result
}

func parsePDF(data []byte) (importDoc, error) {
	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return importDoc{}, errors.New("invalid PDF document")
	}
	blocks := make([]importNode, 0)
	for pageNumber := 1; pageNumber <= reader.NumPage(); pageNumber++ {
		text, err := reader.Page(pageNumber).GetPlainText(nil)
		if err != nil {
			return importDoc{}, errors.New("could not extract PDF text")
		}
		for _, line := range strings.Split(text, "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				blocks = append(blocks, importParagraph(importText(line)))
			}
		}
	}
	if len(blocks) == 0 {
		return importDoc{}, errors.New("PDF does not contain extractable text")
	}
	return importDoc{Type: "doc", Content: blocks}, nil
}

func normalizeImportAlignment(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "center":
		return "center"
	case "right", "end":
		return "right"
	case "justify", "both":
		return "justify"
	case "left", "start":
		return "left"
	default:
		return ""
	}
}
