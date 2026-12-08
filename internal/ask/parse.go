package ask

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strings"

	"github.com/titpetric/task-ui/storage"
)

// phpFunc and phpType name a PHP declaration's line.
var (
	phpFunc = regexp.MustCompile(`^\s*(?:(?:public|protected|private|static|final|abstract)\s+)*function\s+([A-Za-z_]\w*)`)
	phpType = regexp.MustCompile(`^\s*(?:abstract\s+|final\s+)?(?:class|interface|trait|enum)\s+([A-Za-z_]\w*)`)
)

// parse returns a file's chunks and symbols, its refs filtered to the declared names.
func parse(rel string, src []byte, declared map[string]bool) ([]storage.AskChunk, []storage.AskSymbol) {
	switch ext(rel) {
	case ".md", ".markdown":
		return markdownChunks(string(src)), nil
	case ".go":
		return goParse(rel, src, declared)
	case ".php":
		return phpParse(rel, src)
	}
	return nil, nil
}

// ext returns a path's extension, lowercased.
func ext(path string) string {
	if i := strings.LastIndexByte(path, '.'); i >= 0 {
		return strings.ToLower(path[i:])
	}
	return ""
}

// markdownChunks cuts a markdown document into the sentences of its prose,
// each chunk naming the line it starts and ends at. A heading, a list item, a
// table and a fenced block are chunks of their own: a table row split from its
// header renders as no table at all, and half a code block is no code.
func markdownChunks(text string) []storage.AskChunk {
	lines := strings.Split(text, "\n")
	var chunks []storage.AskChunk
	i := 0
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i = 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				i++
				break
			}
		}
	}
	for i < len(lines) {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			i++
			continue
		}
		if fence, ok := fenceOf(trimmed); ok {
			start := i
			i++
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), fence) {
				i++
			}
			if i < len(lines) {
				i++
			}
			chunks = append(chunks, lineChunk(lines, start, i))
			continue
		}
		if isHeading(lines[i]) {
			chunks = append(chunks, lineChunk(lines, i, i+1))
			i++
			continue
		}
		if strings.HasPrefix(trimmed, "|") {
			start := i
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
				i++
			}
			chunks = append(chunks, lineChunk(lines, start, i))
			continue
		}
		if isListItem(trimmed) {
			start := i
			i++
			for i < len(lines) && continues(lines[i]) {
				i++
			}
			chunks = append(chunks, lineChunk(lines, start, i))
			continue
		}
		start := i
		for i < len(lines) && continues(lines[i]) {
			i++
		}
		chunks = append(chunks, sentenceChunks(lines, start, i)...)
	}
	for i := range chunks {
		chunks[i].Ordinal = i
	}
	return chunks
}

// continues reports a line that stays in the block before it: not blank and
// opening no heading, table, list item or fenced block.
func continues(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || isHeading(line) || strings.HasPrefix(trimmed, "|") || isListItem(trimmed) {
		return false
	}
	_, fenced := fenceOf(trimmed)
	return !fenced
}

// fenceOf returns the fence a line opens, "" for a line that opens none.
func fenceOf(trimmed string) (string, bool) {
	for _, fence := range []string{"```", "~~~"} {
		if strings.HasPrefix(trimmed, fence) {
			return fence, true
		}
	}
	return "", false
}

// isHeading reports whether a line opens an ATX heading.
func isHeading(line string) bool {
	trimmed := strings.TrimSpace(line)
	hashes := 0
	for hashes < len(trimmed) && trimmed[hashes] == '#' {
		hashes++
	}
	return hashes > 0 && hashes <= 6 && (hashes == len(trimmed) || trimmed[hashes] == ' ')
}

// isListItem reports whether a line opens a bullet or a numbered item.
func isListItem(trimmed string) bool {
	if len(trimmed) >= 2 && strings.ContainsRune("-*+", rune(trimmed[0])) && trimmed[1] == ' ' {
		return true
	}
	digits := 0
	for digits < len(trimmed) && trimmed[digits] >= '0' && trimmed[digits] <= '9' {
		digits++
	}
	return digits > 0 && digits+1 < len(trimmed) && (trimmed[digits] == '.' || trimmed[digits] == ')') && trimmed[digits+1] == ' '
}

// lineChunk is a run of lines with its blank edges dropped, as one chunk.
func lineChunk(lines []string, from, to int) storage.AskChunk {
	for from < to && strings.TrimSpace(lines[from]) == "" {
		from++
	}
	for to > from && strings.TrimSpace(lines[to-1]) == "" {
		to--
	}
	return storage.AskChunk{Text: strings.Join(lines[from:to], "\n"), Start: from + 1, End: to}
}

// abbreviations are a word's ending through which a full stop continues the sentence.
var abbreviations = map[string]bool{
	"e.g": true, "i.e": true, "etc": true, "vs": true, "cf": true, "approx": true,
	"mr": true, "mrs": true, "ms": true, "dr": true, "prof": true, "fig": true,
	"no": true, "incl": true, "resp": true, "al": true,
}

// sentenceChunks cuts a paragraph at its sentence ends, each sentence keeping
// the line it started on and the line it ended on. A paragraph that reads as
// one sentence is one chunk.
func sentenceChunks(lines []string, from, to int) []storage.AskChunk {
	var text strings.Builder
	var lineAt []int
	for i := from; i < to; i++ {
		if i > from {
			text.WriteByte(' ')
			lineAt = append(lineAt, i+1)
		}
		for j := 0; j < len(lines[i]); j++ {
			lineAt = append(lineAt, i+1)
		}
		text.WriteString(lines[i])
	}
	src := text.String()
	var chunks []storage.AskChunk
	start, inCode := 0, false
	for i := 0; i < len(src); i++ {
		if src[i] == '`' {
			inCode = !inCode
			continue
		}
		if inCode || (src[i] != '.' && src[i] != '!' && src[i] != '?') || !sentenceEnd(src, i) {
			continue
		}
		chunks = addSentence(sentence(src, lineAt, start, i+1), chunks)
		start = i + 1
	}
	return addSentence(sentence(src, lineAt, start, len(src)), chunks)
}

// addSentence appends a sentence that holds text, and nothing for a blank span.
func addSentence(one storage.AskChunk, chunks []storage.AskChunk) []storage.AskChunk {
	if one.Text == "" {
		return chunks
	}
	return append(chunks, one)
}

// sentence is one trimmed span of a paragraph, with the line it starts and ends on.
func sentence(src string, lineAt []int, from, to int) storage.AskChunk {
	for from < to && (src[from] == ' ' || src[from] == '\t') {
		from++
	}
	for to > from && (src[to-1] == ' ' || src[to-1] == '\t') {
		to--
	}
	if from >= to {
		return storage.AskChunk{}
	}
	return storage.AskChunk{Text: src[from:to], Start: lineAt[from], End: lineAt[to-1]}
}

// sentenceEnd reports whether the punctuation at i ends a sentence: a space
// follows it, the next word opens with a capital, a digit, a quote or a
// bracket, and the stop is no abbreviation and no decimal point.
func sentenceEnd(src string, i int) bool {
	next := i + 1
	for next < len(src) && (src[next] == ' ' || src[next] == '\t' || src[next] == '\n') {
		next++
	}
	if next >= len(src) {
		return true
	}
	if next == i+1 {
		return false
	}
	if i > 0 && next < len(src) && isDigit(src[i-1]) && isDigit(src[next]) {
		return false
	}
	word := strings.ToLower(stopWord(src, i))
	if abbreviations[word] {
		return false
	}
	c := src[next]
	return c >= 'A' && c <= 'Z' || isDigit(c) || strings.ContainsRune("\"'`([*#>-", rune(c))
}

// stopWord is the word a full stop at i closes, without the stop itself.
func stopWord(src string, i int) string {
	start := i
	for start > 0 && (isLetter(src[start-1]) || src[start-1] == '.') {
		start--
	}
	return src[start:i]
}

// isLetter reports whether b is an ASCII letter.
func isLetter(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// isDigit reports whether b is an ASCII digit.
func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

// goParse returns a Go file's chunks and symbols, a ref to a declared name of the checkout.
func goParse(rel string, src []byte, declared map[string]bool) ([]storage.AskChunk, []storage.AskSymbol) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, rel, src, parser.ParseComments)
	if err != nil {
		return nil, nil
	}
	lines := strings.Split(string(src), "\n")
	var chunks []storage.AskChunk
	var symbols []storage.AskSymbol
	add := func(doc *ast.CommentGroup, name, kind, parent string, pos token.Pos, refs []string) {
		line := fset.Position(pos).Line
		sig := strings.TrimSpace(lineAt(lines, line))
		text, start := sig, line
		if doc != nil {
			text = strings.TrimSpace(doc.Text()) + "\n\n" + sig
			start = fset.Position(doc.Pos()).Line
		}
		chunks = append(chunks, storage.AskChunk{Ordinal: len(chunks), Text: text, Start: start, End: line})
		symbols = append(symbols, storage.AskSymbol{Name: name, Kind: kind, File: rel, Line: line, Signature: sig, Parent: parent, Refs: refs})
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			name, parent, kind := d.Name.Name, "", "func"
			if d.Recv != nil && len(d.Recv.List) > 0 {
				parent, kind = recvName(d.Recv.List[0].Type), "method"
			}
			add(d.Doc, name, kind, parent, d.Pos(), bodyRefs(d.Body, declared))
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					add(specDoc(s.Doc, d.Doc), s.Name.Name, "type", "", s.Pos(), nil)
				case *ast.ValueSpec:
					names := make([]string, 0, len(s.Names))
					for _, name := range s.Names {
						names = append(names, name.Name)
					}
					add(specDoc(s.Doc, d.Doc), strings.Join(names, ", "), strings.ToLower(d.Tok.String()), "", s.Pos(), nil)
				}
			}
		}
	}
	return chunks, symbols
}

// specDoc returns the doc of a spec, or of the declaration around it.
func specDoc(spec, decl *ast.CommentGroup) *ast.CommentGroup {
	if spec != nil {
		return spec
	}
	return decl
}

// recvName returns the type name of a method receiver.
func recvName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return recvName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return recvName(t.X)
	case *ast.IndexListExpr:
		return recvName(t.X)
	}
	return ""
}

// bodyRefs returns the declared names a function body reaches, once each.
func bodyRefs(body *ast.BlockStmt, declared map[string]bool) []string {
	if body == nil {
		return nil
	}
	seen := map[string]bool{}
	var refs []string
	ast.Inspect(body, func(node ast.Node) bool {
		var name string
		switch n := node.(type) {
		case *ast.Ident:
			name = n.Name
		case *ast.SelectorExpr:
			name = n.Sel.Name
		default:
			return true
		}
		if declared[name] && !seen[name] {
			seen[name] = true
			refs = append(refs, name)
		}
		return true
	})
	return refs
}

// phpParse returns the chunks and symbols of a PHP file, one per documented declaration.
func phpParse(rel string, src []byte) ([]storage.AskChunk, []storage.AskSymbol) {
	var chunks []storage.AskChunk
	var symbols []storage.AskSymbol
	var doc []string
	docStart := -1
	inDoc := false
	class := ""
	for i, line := range strings.Split(string(src), "\n") {
		trimmed := strings.TrimSpace(line)
		if inDoc {
			doc = append(doc, trimmed)
			if strings.Contains(trimmed, "*/") {
				inDoc = false
			}
			continue
		}
		if strings.HasPrefix(trimmed, "/**") {
			doc, docStart, inDoc = []string{trimmed}, i, !strings.Contains(trimmed, "*/")
			continue
		}
		kind, name := "", ""
		if m := phpType.FindStringSubmatch(line); m != nil {
			kind, name, class = "type", m[1], m[1]
		} else if m := phpFunc.FindStringSubmatch(line); m != nil {
			kind, name = "func", m[1]
		}
		if kind == "" {
			doc, docStart = nil, -1
			continue
		}
		text, start := trimmed, i+1
		if len(doc) > 0 {
			text, start = strings.Join(doc, "\n")+"\n\n"+trimmed, docStart+1
		}
		parent := ""
		if kind == "func" {
			parent = class
		}
		chunks = append(chunks, storage.AskChunk{Ordinal: len(chunks), Text: text, Start: start, End: i + 1})
		symbols = append(symbols, storage.AskSymbol{Name: name, Kind: kind, File: rel, Line: i + 1, Signature: trimmed, Parent: parent})
		doc, docStart = nil, -1
	}
	return chunks, symbols
}

// lineAt returns line number n of lines, "" past the end.
func lineAt(lines []string, n int) string {
	if n < 1 || n > len(lines) {
		return ""
	}
	return lines[n-1]
}
