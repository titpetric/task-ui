package ask

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strings"

	"github.com/titpetric/task-ui/storage"
)

// chunkSize bounds the characters of one chunk; a longer section is split at a line.
const chunkSize = 2000

// phpFunc and phpType name a PHP declaration's line.
var (
	phpFunc = regexp.MustCompile(`^\s*(?:(?:public|protected|private|static|final|abstract)\s+)*function\s+([A-Za-z_]\w*)`)
	phpType = regexp.MustCompile(`^\s*(?:abstract\s+|final\s+)?(?:class|interface|trait|enum)\s+([A-Za-z_]\w*)`)
)

// parse returns the chunks and symbols of a file at rel, its refs filtered to the declared names.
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

// ext returns the extension of a path, lowercased.
func ext(path string) string {
	if i := strings.LastIndexByte(path, '.'); i >= 0 {
		return strings.ToLower(path[i:])
	}
	return ""
}

// markdownChunks cuts a markdown document at its headings.
func markdownChunks(text string) []storage.AskChunk {
	lines := strings.Split(text, "\n")
	var chunks []storage.AskChunk
	start := 0
	for i, line := range lines {
		if i > start && isHeading(line) {
			chunks = appendSection(chunks, lines, start, i)
			start = i
		}
	}
	return appendSection(chunks, lines, start, len(lines))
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

// appendSection adds the lines from to to as one chunk, split when it runs past chunkSize.
func appendSection(chunks []storage.AskChunk, lines []string, from, to int) []storage.AskChunk {
	for from < to && strings.TrimSpace(lines[from]) == "" {
		from++
	}
	for to > from && strings.TrimSpace(lines[to-1]) == "" {
		to--
	}
	text := strings.Join(lines[from:to], "\n")
	start := from + 1
	for len(text) > chunkSize {
		cut := strings.LastIndex(text[:chunkSize], "\n")
		if cut <= 0 {
			cut = chunkSize
		}
		piece := text[:cut]
		chunks = append(chunks, storage.AskChunk{Ordinal: len(chunks), Text: piece, Start: start, End: start + strings.Count(piece, "\n")})
		start += strings.Count(piece, "\n") + 1
		text = strings.TrimLeft(text[cut:], "\n")
	}
	if strings.TrimSpace(text) != "" {
		chunks = append(chunks, storage.AskChunk{Ordinal: len(chunks), Text: text, Start: start, End: start + strings.Count(text, "\n")})
	}
	return chunks
}

// goParse returns the chunks and symbols of a Go file, a ref to a declared name of the checkout.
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
