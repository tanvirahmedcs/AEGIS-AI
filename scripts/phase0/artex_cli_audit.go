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

type FlagRecord struct {
	Name string
	Kind string
	Default string
	Usage string
	File string
	Line int
}

type CallRecord struct {
	Call string
	Argument string
	File string
	Line int
}

type EntryRecord struct {
	Name string
	EntryPoint string
	Files []string
	Imports []string
	Flags []FlagRecord
	Args []CallRecord
	Environment []CallRecord
	Executables []CallRecord
	FileOperations []CallRecord
	NetworkOperations []CallRecord
	ExitOperations []CallRecord
	StandardStreams []CallRecord
	FlagParseCalls []CallRecord
}

func exprText(fset *token.FileSet, expr ast.Expr) string {
	if expr == nil { return "" }
	var b strings.Builder
	if err := formatNode(&b, fset, expr); err != nil { return "" }
	return b.String()
}

func formatNode(b *strings.Builder, fset *token.FileSet, node ast.Node) error {
	return printerNode(b, fset, node)
}

func printerNode(b *strings.Builder, fset *token.FileSet, node ast.Node) error {
	return format.Node(b, fset, node)
}

func literal(fset *token.FileSet, expr ast.Expr) string {
	if value, ok := expr.(*ast.BasicLit); ok {
		if value.Kind == token.STRING {
			s, err := strconv.Unquote(value.Value)
			if err == nil { return s }
		}
		return value.Value
	}
	return exprText(fset, expr)
}

func callName(fun ast.Expr) (string, string) {
	switch x := fun.(type) {
	case *ast.SelectorExpr:
		return exprIdent(x.X), x.Sel.Name
	case *ast.Ident:
		return "", x.Name
	}
	return "", ""
}

func exprIdent(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return exprIdent(x.X) + "." + x.Sel.Name
	}
	return ""
}

func flagNameIndex(method string) (string, int, int, int, bool) {
	switch method {
	case "StringVar", "BoolVar", "IntVar", "Int64Var", "DurationVar":
		return method, 1, 2, 3, true
	case "String", "Bool", "Int", "Int64", "Duration":
		return method, 0, 1, 2, true
	case "Var":
		return method, 1, -1, 2, true
	case "Func":
		return method, 0, -1, 1, true
	}
	return "", -1, -1, -1, false
}

func appendCall(dst *[]CallRecord, call, arg, file string, line int) {
	*dst = append(*dst, CallRecord{Call: call, Argument: arg, File: file, Line: line})
}

func main() {
	root := flag.String("root", ".", "ARTEX repository root")
	out := flag.String("out", "artex-cli-contracts.json", "output JSON path")
	flag.Parse()
	rootAbs, err := filepath.Abs(*root)
	if err != nil { panic(err) }
	fset := token.NewFileSet()
	entries := []EntryRecord{}
	cmdRoot := filepath.Join(rootAbs, "cmd")
	dirs, err := os.ReadDir(cmdRoot)
	if err != nil { panic(err) }
	for _, dir := range dirs {
		if !dir.IsDir() { continue }
		entryPath := filepath.Join(cmdRoot, dir.Name(), "main.go")
		if _, err := os.Stat(entryPath); err != nil { continue }
		entry := EntryRecord{Name: dir.Name(), EntryPoint: filepath.ToSlash(strings.TrimPrefix(entryPath, rootAbs+string(os.PathSeparator)))}
		filePaths, _ := filepath.Glob(filepath.Join(cmdRoot, dir.Name(), "**", "*.go"))
		// filepath.Glob does not recurse; include direct package files and main.go.
		direct, _ := filepath.Glob(filepath.Join(cmdRoot, dir.Name(), "*.go"))
		filePaths = append(filePaths, direct...)
		seen := map[string]bool{}
		for _, file := range filePaths {
			if seen[file] { continue }; seen[file] = true
			entry.Files = append(entry.Files, filepath.ToSlash(strings.TrimPrefix(file, rootAbs+string(os.PathSeparator))))
			parsed, parseErr := parser.ParseFile(fset, file, nil, parser.ParseComments)
			if parseErr != nil { continue }
			for _, imp := range parsed.Imports {
				value, err := strconv.Unquote(imp.Path.Value)
				if err == nil { entry.Imports = append(entry.Imports, value) }
			}
			ast.Inspect(parsed, func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.SelectorExpr:
					if id, ok := n.X.(*ast.Ident); ok && id.Name == "os" {
						switch n.Sel.Name {
						case "Args":
							appendCall(&entry.Args, "os.Args", "", entry.Files[len(entry.Files)-1], fset.Position(n.Pos()).Line)
						case "Stdin", "Stdout", "Stderr":
							appendCall(&entry.StandardStreams, "os."+n.Sel.Name, "", entry.Files[len(entry.Files)-1], fset.Position(n.Pos()).Line)
						}
					}
				case *ast.CallExpr:
					receiver, method := callName(n.Fun)
					fileRel := entry.Files[len(entry.Files)-1]
					line := fset.Position(n.Pos()).Line
					if name, nameIndex, defaultIndex, usageIndex, ok := flagNameIndex(method); ok && (receiver == "flag" || receiver == "fs" || strings.Contains(strings.ToLower(receiver), "flag")) && len(n.Args) > nameIndex {
						entry.Flags = append(entry.Flags, FlagRecord{
							Name: literal(fset, n.Args[nameIndex]), Kind: name,
							Default: func() string { if defaultIndex >= 0 && len(n.Args) > defaultIndex { return literal(fset, n.Args[defaultIndex]) }; return "" }(),
							Usage: func() string { if usageIndex >= 0 && len(n.Args) > usageIndex { return literal(fset, n.Args[usageIndex]) }; return "" }(),
							File: fileRel, Line: line,
						})
					}
					full := receiver + "." + method
					if receiver == "" { full = method }
					switch {
					case full == "os.Getenv" || full == "os.LookupEnv":
						arg := ""; if len(n.Args)>0 { arg=literal(fset,n.Args[0]) }
						appendCall(&entry.Environment, full, arg, fileRel, line)
					case strings.HasSuffix(full, ".Command") || strings.HasSuffix(full, ".CommandContext"):
						arg := ""; index := 0; if strings.HasSuffix(full, ".CommandContext") { index = 1 }; if len(n.Args)>index { arg=literal(fset,n.Args[index]) }
						appendCall(&entry.Executables, full, arg, fileRel, line)
					case full == "os.Open" || full == "os.Create" || full == "os.OpenFile" || full == "os.ReadFile" || full == "os.WriteFile" || full == "os.MkdirAll" || full == "os.Remove" || full == "os.RemoveAll" || full == "os.Stat" || full == "ioutil.ReadFile" || full == "ioutil.WriteFile":
						arg := ""; if len(n.Args)>0 { arg=literal(fset,n.Args[0]) }
						appendCall(&entry.FileOperations, full, arg, fileRel, line)
					case full == "http.ListenAndServe" || full == "http.ListenAndServeTLS" || full == "net.Listen" || full == "net.Dial" || full == "http.Get" || full == "http.Post":
						arg := ""; if len(n.Args)>0 { arg=literal(fset,n.Args[0]) }
						appendCall(&entry.NetworkOperations, full, arg, fileRel, line)
					case full == "os.Exit" || full == "log.Fatal" || full == "log.Fatalf" || full == "log.Fatalln":
						appendCall(&entry.ExitOperations, full, "", fileRel, line)
					case method == "Parse" && (receiver == "flag" || receiver == "fs" || strings.Contains(strings.ToLower(receiver), "flag")):
						appendCall(&entry.FlagParseCalls, full, "", fileRel, line)
					}
				}
				return true
			})
		}
		sort.Strings(entry.Files)
		sort.Strings(entry.Imports)
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i,j int) bool { return entries[i].Name < entries[j].Name })
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil { panic(err) }
	if err := os.MkdirAll(filepath.Dir(*out), 0755); err != nil && filepath.Dir(*out) != "." { panic(err) }
	if err := os.WriteFile(*out, append(data, '\n'), 0644); err != nil { panic(err) }
	mdPath := strings.TrimSuffix(*out, filepath.Ext(*out)) + ".md"
	file, err := os.Create(mdPath); if err != nil { panic(err) }; defer file.Close()
	fmt.Fprintln(file, "# ARTEX CLI entrypoint static inventory")
	fmt.Fprintln(file)
	fmt.Fprintf(file, "Entrypoints found: %d. Source pin: 80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091.\\n\\n", len(entries))
	fmt.Fprintln(file, "| CLI | Entrypoint | Go files | Flags | Args reads | Env reads | External commands | File operations | Network operations | Exit calls |")
	fmt.Fprintln(file, "|---|---|---:|---:|---:|---:|---:|---:|---:|---:|")
	for _, e := range entries {
		fmt.Fprintf(file, "| %s | %s | %d | %d | %d | %d | %d | %d | %d | %d |\\n", e.Name, e.EntryPoint, len(e.Files), len(e.Flags), len(e.Args), len(e.Environment), len(e.Executables), len(e.FileOperations), len(e.NetworkOperations), len(e.ExitOperations))
	}
	for _, e := range entries {
		fmt.Fprintf(file, "\\n## %s\\n\\n", e.Name)
		fmt.Fprintf(file, "- Entrypoint: %s\\n- Source files: %s\\n- Imports: %s\\n", e.EntryPoint, strings.Join(e.Files, ", "), strings.Join(e.Imports, ", "))
		if len(e.Flags)>0 {
			fmt.Fprintln(file, "\\n### Flags\\n\\n| Name | Kind | Default | Usage | Source |\\n|---|---|---|---|---|")
			for _, f := range e.Flags { fmt.Fprintf(file, "| %s | %s | %s | %s | %s:%d |\\n", f.Name, f.Kind, f.Default, strings.ReplaceAll(f.Usage,"|","\\\\|"), f.File, f.Line) }
		}
		sections := []struct { title string; calls []CallRecord }{
			{"Environment reads", e.Environment}, {"Argument reads", e.Args},
			{"External command calls", e.Executables}, {"File operations", e.FileOperations},
			{"Network operations", e.NetworkOperations}, {"Exit calls", e.ExitOperations},
			{"Flag parsing", e.FlagParseCalls}, {"Standard streams", e.StandardStreams},
		}
		for _, section := range sections {
			if len(section.calls)==0 { continue }
			fmt.Fprintf(file, "\\n### %s\\n\\n", section.title)
			for _, c := range section.calls { fmt.Fprintf(file, "- %s %s (%s:%d)\\n", c.Call, c.Argument, c.File, c.Line) }
		}
	}
}
