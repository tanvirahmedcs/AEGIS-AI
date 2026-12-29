// phase0-artex-contracts emits a source-derived route/handler inventory for a pinned ARTEX checkout.
// It is intentionally static: it does not execute handlers or claim complete transitive side effects.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Field struct {
	Name string `json:"name"`
	Type string `json:"type"`
	JSON string `json:"json,omitempty"`
}

type Route struct {
	Pattern string `json:"pattern"`
	PatternStatic bool `json:"pattern_static"`
	Permission string `json:"permission"`
	Handler string `json:"handler"`
	RegistrationFile string `json:"registration_file"`
	RegistrationLine int `json:"registration_line"`
	HandlerFile string `json:"handler_file,omitempty"`
	HandlerLine int `json:"handler_line,omitempty"`
	Signature string `json:"signature,omitempty"`
	RequestTypes []string `json:"request_types,omitempty"`
	RequestFields []Field `json:"request_fields,omitempty"`
	QueryAndPathParams []string `json:"query_and_path_params,omitempty"`
	StatusExpressions []string `json:"status_expressions,omitempty"`
	ResponseExpressions []string `json:"response_expressions,omitempty"`
	DBLikeCalls []string `json:"db_like_calls,omitempty"`
	FileIOCalls []string `json:"file_io_calls,omitempty"`
	Async bool `json:"async"`
	Streaming bool `json:"streaming"`
	HandlerFound bool `json:"handler_found"`
}

type Source struct {
	Path string
	File *ast.File
}

func exprString(fset *token.FileSet, n ast.Node) string {
	if n == nil { return "" }
	var b strings.Builder
	if err := format.Node(&b, fset, n); err != nil { return "" }
	return b.String()
}

func receiverIsServer(fn *ast.FuncDecl) bool {
	if fn.Recv == nil || len(fn.Recv.List) == 0 { return false }
	t := fn.Recv.List[0].Type
	if p, ok := t.(*ast.StarExpr); ok { t = p.X }
	id, ok := t.(*ast.Ident)
	return ok && id.Name == "Server"
}

func stringLit(n ast.Expr) string {
	lit, ok := n.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING { return "" }
	v, err := strconv.Unquote(lit.Value)
	if err != nil { return "" }
	return v
}

func callSelector(fset *token.FileSet, call *ast.CallExpr) (string, string) {
	s, ok := call.Fun.(*ast.SelectorExpr)
	if !ok { return "", "" }
	return exprString(fset, s.X), s.Sel.Name
}

func collectStructFields(ts *ast.TypeSpec, fset *token.FileSet) []Field {
	st, ok := ts.Type.(*ast.StructType)
	if !ok { return nil }
	var out []Field
	for _, field := range st.Fields.List {
		typ := exprString(fset, field.Type)
		tag := ""
		if field.Tag != nil { tag, _ = strconv.Unquote(field.Tag.Value) }
		jsonName := ""
		if tag != "" {
			for _, item := range strings.Split(tag, " ") {
				if strings.HasPrefix(item, "json:") {
					raw := strings.Trim(strings.TrimPrefix(item, "json:"), "\"")
					jsonName = strings.Split(raw, ",")[0]
				}
			}
		}
		if len(field.Names) == 0 {
			out = append(out, Field{Name: typ, Type: typ})
		} else {
			for _, name := range field.Names {
				j := jsonName
				if j == "" { j = name.Name }
				out = append(out, Field{Name: name.Name, Type: typ, JSON: j})
			}
		}
	}
	return out
}

func main() {
	root := flag.String("root", "server", "ARTEX server source directory")
	outPath := flag.String("out", "artex-handler-contracts.json", "output JSON path")
	flag.Parse()

	fset := token.NewFileSet()
	var sources []Source
	namedTypes := map[string]*ast.TypeSpec{}
	handlers := map[string]*ast.FuncDecl{}

	err := filepath.WalkDir(*root, func(path string, d os.DirEntry, err error) error {
		if err != nil { return err }
		if d.IsDir() { return nil }
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") { return nil }
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil { return fmt.Errorf("parse %s: %w", path, err) }
		sources = append(sources, Source{Path: path, File: file})
		for _, decl := range file.Decls {
			switch x := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range x.Specs {
					if ts, ok := spec.(*ast.TypeSpec); ok { namedTypes[ts.Name.Name] = ts }
				}
			case *ast.FuncDecl:
				if receiverIsServer(x) { handlers[x.Name.Name] = x }
			}
		}
		return nil
	})
	if err != nil { panic(err) }

	var routes []Route
	for _, src := range sources {
		ast.Inspect(src.File, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok { return true }
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "handle" || len(call.Args) < 4 { return true }
			recv, ok := sel.X.(*ast.Ident)
			if !ok || recv.Name != "s" { return true }
			pattern := stringLit(call.Args[1])
			static := pattern != ""
			if pattern == "" { pattern = exprString(fset, call.Args[1]) }
			if pattern == "" { return true }
			permission := exprString(fset, call.Args[2])
			handlerSel, ok := call.Args[3].(*ast.SelectorExpr)
			if !ok { return true }
			handlerID, ok := handlerSel.Sel, true
			if !ok { return true }
			pos := fset.Position(call.Pos())
			routes = append(routes, Route{
				Pattern: pattern, PatternStatic: static, Permission: permission, Handler: handlerID.Name,
				RegistrationFile: src.Path, RegistrationLine: pos.Line,
			})
			return true
		})
	}

	for i := range routes {
		r := &routes[i]
		fn := handlers[r.Handler]
		if fn == nil { continue }
		r.HandlerFound = true
		pos := fset.Position(fn.Pos())
		r.HandlerFile, r.HandlerLine = pos.Filename, pos.Line
		r.Signature = exprString(fset, fn.Type)

		varTypes := map[string]string{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.DeclStmt:
				g, ok := x.Decl.(*ast.GenDecl); if !ok { break }
				for _, spec := range g.Specs {
					v, ok := spec.(*ast.ValueSpec); if !ok { continue }
					typ := exprString(fset, v.Type)
					for _, name := range v.Names { if typ != "" { varTypes[name.Name] = typ } }
				}
			case *ast.AssignStmt:
				for idx, lhs := range x.Lhs {
					id, ok := lhs.(*ast.Ident); if !ok || idx >= len(x.Rhs) { continue }
					if lit, ok := x.Rhs[idx].(*ast.CompositeLit); ok {
						if _, ok := lit.Type.(*ast.StructType); ok { varTypes[id.Name] = exprString(fset, lit.Type) }
					}
				}
			case *ast.GoStmt:
				r.Async = true
			case *ast.BasicLit:
				if x.Kind == token.STRING {
					s, _ := strconv.Unquote(x.Value)
					lower := strings.ToLower(s)
					// Match explicit SSE media/protocol markers only. A generic "sse" substring
					// also occurs in unrelated words such as "asset" and creates false positives.
					if strings.Contains(lower, "text/event-stream") || strings.Contains(lower, "server-sent events") { r.Streaming = true }
				}
			case *ast.TypeAssertExpr:
				if exprString(fset, x.Type) == "http.Flusher" { r.Streaming = true }
			}
			return true
		})

		requestTypeSet := map[string]bool{}
		querySet, statusSet, responseSet, dbSet, fileSet := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr); if !ok { return true }
			recv, method := callSelector(fset, call)
			name := method
			if id, ok := call.Fun.(*ast.Ident); ok { name = id.Name }
			if idx, ok := call.Fun.(*ast.IndexExpr); ok {
				if id, ok := idx.X.(*ast.Ident); ok && strings.Contains(strings.ToLower(id.Name), "decode") { requestTypeSet[exprString(fset, idx.Index)] = true }
			}
			if method == "Get" || method == "Has" || method == "PathValue" {
				for _, a := range call.Args { if s := stringLit(a); s != "" { querySet[method+":"+s] = true } }
			}
			if (method == "Decode" || strings.Contains(strings.ToLower(name), "decodejson") || strings.Contains(strings.ToLower(name), "decodebody")) && len(call.Args) > 0 {
				if u, ok := call.Args[0].(*ast.UnaryExpr); ok {
					if id, ok := u.X.(*ast.Ident); ok {
						if typ := varTypes[id.Name]; typ != "" { requestTypeSet[typ] = true }
					}
				}
			}
			if name == "Unmarshal" && len(call.Args) > 1 {
				if u, ok := call.Args[1].(*ast.UnaryExpr); ok {
					if id, ok := u.X.(*ast.Ident); ok {
						if typ := varTypes[id.Name]; typ != "" { requestTypeSet[typ] = true }
					}
				}
			}
			if name == "writeJSON" || name == "writeErr" || name == "writeError" || name == "writeJSONError" || name == "respondJSON" || name == "Error" || name == "Redirect" {
				for _, a := range call.Args {
					v := exprString(fset, a)
					if strings.Contains(v, "Status") || (len(v) > 0 && v[0] >= '0' && v[0] <= '9') { statusSet[v] = true }
				}
				if len(call.Args) > 0 { responseSet[exprString(fset, call.Args[len(call.Args)-1])] = true }
			}
			if strings.Contains(recv, ".pg") || strings.Contains(recv, "s.m") || strings.Contains(recv, "s.engine") ||
				(method == "Query" || method == "QueryRow" || method == "Exec" || method == "Begin" || method == "Commit" || method == "Rollback" || method == "PatchFinding" || method == "CreateTask") {
				if method != "" { dbSet[recv+"."+method] = true }
			}
			if strings.HasPrefix(recv, "os") || strings.HasPrefix(recv, "io") || strings.HasPrefix(recv, "filepath") {
				fileSet[recv+"."+method] = true
			}
			return true
		})

		for typ := range requestTypeSet {
			r.RequestTypes = append(r.RequestTypes, typ)
			name := strings.TrimPrefix(typ, "*")
			if ts := namedTypes[name]; ts != nil {
				r.RequestFields = append(r.RequestFields, collectStructFields(ts, fset)...)
			}
		}
		for v := range querySet { r.QueryAndPathParams = append(r.QueryAndPathParams, v) }
		for v := range statusSet { r.StatusExpressions = append(r.StatusExpressions, v) }
		for v := range responseSet { r.ResponseExpressions = append(r.ResponseExpressions, v) }
		for v := range dbSet { r.DBLikeCalls = append(r.DBLikeCalls, v) }
		for v := range fileSet { r.FileIOCalls = append(r.FileIOCalls, v) }
		sort.Strings(r.RequestTypes); sort.Strings(r.QueryAndPathParams); sort.Strings(r.StatusExpressions)
		sort.Strings(r.ResponseExpressions); sort.Strings(r.DBLikeCalls); sort.Strings(r.FileIOCalls)
	}

	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Pattern == routes[j].Pattern { return routes[i].Handler < routes[j].Handler }
		return routes[i].Pattern < routes[j].Pattern
	})
	out, err := os.Create(*outPath); if err != nil { panic(err) }
	defer out.Close()
	enc := json.NewEncoder(out); enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{
		"source_root": *root,
		"route_registration_count": len(routes),
		"unique_handler_count": uniqueHandlers(routes),
		"handler_found_count": foundHandlers(routes),
		"routes": routes,
	}); err != nil { panic(err) }
	mdPath := strings.TrimSuffix(*outPath, filepath.Ext(*outPath)) + ".md"
	if err := writeMarkdown(mdPath, routes); err != nil { panic(err) }
	fmt.Printf("wrote %d route registrations; %d unique handlers; %d handlers mapped to source; markdown: %s\n", len(routes), uniqueHandlers(routes), foundHandlers(routes), mdPath)
}

func uniqueHandlers(routes []Route) int {
	m := map[string]bool{}
	for _, r := range routes { m[r.Handler] = true }
	return len(m)
}
func foundHandlers(routes []Route) int {
	m := map[string]bool{}
	for _, r := range routes { if r.HandlerFound { m[r.Handler] = true } }
	return len(m)
}


func markdownCell(value string) string {
	value = strings.ReplaceAll(value, "|", "\\|")
	value = strings.ReplaceAll(value, "\n", " ")
	return value
}

func joinFields(fields []Field) string {
	values := make([]string, 0, len(fields))
	for _, field := range fields {
		values = append(values, field.Name+":"+field.Type+" (json:"+field.JSON+")")
	}
	return strings.Join(values, "; ")
}

func writeMarkdown(path string, routes []Route) error {
	file, err := os.Create(path)
	if err != nil { return err }
	defer file.Close()
	fmt.Fprintln(file, "# ARTEX API route and handler static index")
	fmt.Fprintln(file)
	fmt.Fprintln(file, "This table is generated from Go AST at the pinned source revision. It is a source-navigation and syntax index, not a complete semantic API contract.")
	fmt.Fprintln(file)
	fmt.Fprintf(file, "Parsed route registrations: %d; unique handler symbols: %d; handlers mapped to source: %d.\n\n", len(routes), uniqueHandlers(routes), foundHandlers(routes))
	fmt.Fprintln(file, "| Pattern expression | Static | Permission expression | Handler | Registration source | Handler source | Request types | Request fields | Query/path reads | Status expressions | Response expressions | DB-like calls | File I/O calls | Async | Streaming candidate |")
	fmt.Fprintln(file, "|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|")
	for _, route := range routes {
		handlerSource := ""
		if route.HandlerFile != "" { handlerSource = fmt.Sprintf("%s:%d", route.HandlerFile, route.HandlerLine) }
		registrationSource := fmt.Sprintf("%s:%d", route.RegistrationFile, route.RegistrationLine)
		fmt.Fprintf(file, "| %s | %t | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s | %t | %t |\n",
			markdownCell(route.Pattern), route.PatternStatic, markdownCell(route.Permission),
			markdownCell(route.Handler), markdownCell(registrationSource), markdownCell(handlerSource),
			markdownCell(strings.Join(route.RequestTypes, "; ")), markdownCell(joinFields(route.RequestFields)),
			markdownCell(strings.Join(route.QueryAndPathParams, "; ")), markdownCell(strings.Join(route.StatusExpressions, "; ")),
			markdownCell(strings.Join(route.ResponseExpressions, "; ")), markdownCell(strings.Join(route.DBLikeCalls, "; ")),
			markdownCell(strings.Join(route.FileIOCalls, "; ")), route.Async, route.Streaming)
	}
	return nil
}
