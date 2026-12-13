package main

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/packages"
)

type funcInfo struct {
	pkg  *packages.Package
	decl *ast.FuncDecl
}

type schemaBuilder struct {
	funcs    map[*types.Func]funcInfo
	names    map[string]string // type key -> component name
	byName   map[string]string // component name -> type key
	schemas  map[string]any
	inflight map[string]bool
}

func newSchemaBuilder() *schemaBuilder {
	return &schemaBuilder{
		funcs:    map[*types.Func]funcInfo{},
		names:    map[string]string{},
		byName:   map[string]string{},
		schemas:  map[string]any{},
		inflight: map[string]bool{},
	}
}

func (b *schemaBuilder) indexPackage(pkg *packages.Package) {
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Name == nil {
				continue
			}
			if fn, ok := pkg.TypesInfo.Defs[fd.Name].(*types.Func); ok {
				b.funcs[fn] = funcInfo{pkg: pkg, decl: fd}
			}
		}
	}
}

func (b *schemaBuilder) usedSchemas() map[string]any { return b.schemas }

func (b *schemaBuilder) requestSchema(fn *types.Func) map[string]any {
	info, ok := b.funcs[fn]
	if !ok || info.decl.Body == nil {
		return nil
	}
	return b.requestSchemaBody(info.pkg, info.decl.Body)
}

func (b *schemaBuilder) requestSchemaBody(pkg *packages.Package, body *ast.BlockStmt) map[string]any {
	if pkg == nil || body == nil {
		return nil
	}
	var found types.Type
	b.walkCalls(pkg, body, 3, map[*ast.BlockStmt]bool{}, func(call *ast.CallExpr) {
		if found != nil {
			return
		}
		name := callName(call)
		if name != "BindJSON" && name != "ShouldBindJSON" && name != "ShouldBind" && name != "Bind" {
			return
		}
		for _, arg := range call.Args {
			t := pkg.TypesInfo.TypeOf(arg)
			if u, ok := arg.(*ast.UnaryExpr); ok && u.Op.String() == "&" {
				t = pkg.TypesInfo.TypeOf(u.X)
			}
			if t != nil && !isContextType(t) {
				found = t
			}
		}
	})
	if found == nil {
		return nil
	}
	return b.schemaFor(found)
}

func (b *schemaBuilder) responseSchema(fn *types.Func) map[string]any {
	info, ok := b.funcs[fn]
	if !ok || info.decl.Body == nil {
		return nil
	}
	return b.responseSchemaBody(info.pkg, info.decl.Body)
}

func (b *schemaBuilder) responseSchemaBody(pkg *packages.Package, body *ast.BlockStmt) map[string]any {
	if pkg == nil || body == nil {
		return nil
	}
	best := 999
	var bestType types.Type
	b.walkCalls(pkg, body, 3, map[*ast.BlockStmt]bool{}, func(call *ast.CallExpr) {
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return
		}
		name := sel.Sel.Name
		if name == "List" && len(call.Args) >= 2 {
			if best > 200 {
				for _, arg := range call.Args[1:] {
					t := pkg.TypesInfo.TypeOf(arg)
					if t == nil || isContextType(t) || !isListType(t) {
						continue
					}
					best, bestType = 200, t
					return
				}
			}
			return
		}
		if (name == "OK" || name == "Created") && len(call.Args) >= 2 {
			if best > 200 {
				if t := pkg.TypesInfo.TypeOf(call.Args[1]); t != nil {
					best, bestType = 200, t
				}
			}
			return
		}
		if name != "JSON" || len(call.Args) < 2 {
			return
		}
		status := statusCode(pkg, call.Args[0])
		if status < 200 || status >= 300 {
			return
		}
		if status < best {
			if t := pkg.TypesInfo.TypeOf(call.Args[1]); t != nil {
				best, bestType = status, t
			}
		}
	})
	if bestType == nil {
		return nil
	}
	return b.schemaFor(bestType)
}

// walkCalls visits calls in a handler body and follows local helpers that take
// a gin context, plus inline closures, so responses produced by respondX(c, ...)
// helpers are still resolved.
func (b *schemaBuilder) walkCalls(pkg *packages.Package, body *ast.BlockStmt, depth int, visited map[*ast.BlockStmt]bool, fn func(*ast.CallExpr)) {
	if body == nil || depth < 0 || visited[body] {
		return
	}
	visited[body] = true
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		fn(call)
		if depth == 0 || !hasContextArg(pkg, call) {
			return true
		}
		switch f := call.Fun.(type) {
		case *ast.Ident:
			if callee, ok := pkg.TypesInfo.Uses[f].(*types.Func); ok {
				if info, ok := b.funcs[callee]; ok {
					b.walkCalls(info.pkg, info.decl.Body, depth-1, visited, fn)
				}
			}
		case *ast.SelectorExpr:
			if callee, ok := pkg.TypesInfo.Uses[f.Sel].(*types.Func); ok {
				if info, ok := b.funcs[callee]; ok {
					b.walkCalls(info.pkg, info.decl.Body, depth-1, visited, fn)
				}
			}
		}
		for _, arg := range call.Args {
			switch a := arg.(type) {
			case *ast.FuncLit:
				b.walkCalls(pkg, a.Body, depth-1, visited, fn)
			case *ast.Ident:
				if f, ok := pkg.TypesInfo.Uses[a].(*types.Func); ok {
					if info, ok := b.funcs[f]; ok {
						b.walkCalls(info.pkg, info.decl.Body, depth-1, visited, fn)
					}
				}
			case *ast.SelectorExpr:
				if f, ok := pkg.TypesInfo.Uses[a.Sel].(*types.Func); ok {
					if info, ok := b.funcs[f]; ok {
						b.walkCalls(info.pkg, info.decl.Body, depth-1, visited, fn)
					}
				}
			}
		}
		return true
	})
}

func hasContextArg(pkg *packages.Package, call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		if t := pkg.TypesInfo.TypeOf(arg); t != nil && isContextType(t) {
			return true
		}
	}
	return false
}

func callName(call *ast.CallExpr) string {
	switch f := call.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}

func statusCode(pkg *packages.Package, e ast.Expr) int {
	switch v := e.(type) {
	case *ast.BasicLit:
		switch v.Value {
		case "200":
			return 200
		case "201":
			return 201
		case "202":
			return 202
		}
	case *ast.SelectorExpr:
		if v.Sel.Name == "StatusOK" {
			return 200
		}
		if v.Sel.Name == "StatusCreated" {
			return 201
		}
		if v.Sel.Name == "StatusAccepted" {
			return 202
		}
	}
	return 0
}

func isContextType(t types.Type) bool {
	s := t.String()
	return strings.Contains(s, "gin.Context") || s == "context.Context"
}

func isListType(t types.Type) bool {
	switch t.Underlying().(type) {
	case *types.Slice, *types.Array:
		return true
	}
	return false
}

func (b *schemaBuilder) refFor(t types.Type) string {
	if t == nil {
		return ""
	}
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return ""
	}
	if _, ok := named.Underlying().(*types.Struct); !ok {
		return ""
	}
	obj := named.Obj()
	if obj == nil || obj.Pkg() == nil {
		return ""
	}
	key := obj.Pkg().Path() + "." + obj.Name()
	name, ok := b.names[key]
	if !ok {
		name = b.componentName(obj)
		b.names[key] = name
		b.byName[name] = key
	}
	if _, built := b.schemas[name]; !built && !b.inflight[key] {
		b.inflight[key] = true
		b.schemas[name] = b.structSchema(named.Underlying().(*types.Struct))
		delete(b.inflight, key)
	}
	return "#/components/schemas/" + name
}

func (b *schemaBuilder) componentName(obj *types.TypeName) string {
	name := obj.Name()
	if _, taken := b.byName[name]; !taken {
		return name
	}
	pkg := obj.Pkg().Name()
	pkg = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return -1
	}, pkg)
	candidate := pkg + "_" + name
	i := 2
	for {
		if _, taken := b.byName[candidate]; !taken {
			return candidate
		}
		candidate = pkg + "_" + name + "_" + itoa(i)
		i++
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var out []byte
	for i > 0 {
		out = append([]byte{byte('0' + i%10)}, out...)
		i /= 10
	}
	return string(out)
}

func (b *schemaBuilder) structSchema(st *types.Struct) map[string]any {
	props := map[string]any{}
	required := []string{}
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		if !f.Exported() {
			continue
		}
		tag := st.Tag(i)
		jsonName, opts := jsonTag(tag)
		if jsonName == "-" {
			continue
		}
		if f.Anonymous() && jsonName == "" {
			if embedded := b.inlineStruct(f.Type()); embedded != nil {
				for k, v := range embedded.props {
					props[k] = v
				}
				required = append(required, embedded.required...)
				continue
			}
		}
		if jsonName == "" {
			jsonName = f.Name()
		}
		props[jsonName] = b.schemaFor(f.Type())
		if !strings.Contains(opts, "omitempty") {
			if _, isPtr := f.Type().(*types.Pointer); !isPtr {
				required = append(required, jsonName)
			}
		}
	}
	out := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

type inline struct {
	props    map[string]any
	required []string
}

func (b *schemaBuilder) inlineStruct(t types.Type) *inline {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	sch := b.structSchema(st)
	props, _ := sch["properties"].(map[string]any)
	req, _ := sch["required"].([]string)
	return &inline{props: props, required: req}
}

func jsonTag(tag string) (string, string) {
	for _, part := range strings.Split(tag, " ") {
		if strings.HasPrefix(part, `json:"`) {
			v := strings.TrimSuffix(strings.TrimPrefix(part, `json:"`), `"`)
			bits := strings.Split(v, ",")
			name := bits[0]
			opts := strings.Join(bits[1:], ",")
			if name == "" {
				name = ""
			}
			return name, opts
		}
	}
	return "", ""
}

func (b *schemaBuilder) schemaFor(t types.Type) map[string]any {
	if t == nil {
		return map[string]any{}
	}
	switch v := t.(type) {
	case *types.Alias:
		return b.schemaFor(types.Unalias(v))
	case *types.Pointer:
		return b.schemaFor(v.Elem())
	case *types.Slice:
		if basic, ok := v.Elem().(*types.Basic); ok && basic.Kind() == types.Byte {
			return map[string]any{"type": "string", "format": "byte"}
		}
		return map[string]any{"type": "array", "items": b.schemaFor(v.Elem())}
	case *types.Array:
		return map[string]any{"type": "array", "items": b.schemaFor(v.Elem())}
	case *types.Map:
		if v.Key().Underlying().String() == "string" {
			return map[string]any{"type": "object", "additionalProperties": b.schemaFor(v.Elem())}
		}
		return map[string]any{"type": "object", "additionalProperties": true}
	case *types.Interface:
		return map[string]any{}
	case *types.Named:
		obj := v.Obj()
		if obj != nil && obj.Pkg() != nil {
			p := obj.Pkg().Path()
			if strings.Contains(p, "gorm.io/datatypes") || (p == "encoding/json" && obj.Name() == "RawMessage") {
				return map[string]any{"type": "object", "additionalProperties": true}
			}
			if p == "time" && obj.Name() == "Time" {
				return map[string]any{"type": "string", "format": "date-time"}
			}
			if strings.Contains(p, "google/uuid") && obj.Name() == "UUID" {
				return map[string]any{"type": "string", "format": "uuid"}
			}
		}
		if _, ok := v.Underlying().(*types.Struct); ok {
			if ref := b.refFor(v); ref != "" {
				return map[string]any{"$ref": ref}
			}
			return map[string]any{"type": "object"}
		}
		return b.schemaFor(v.Underlying())
	case *types.Basic:
		switch {
		case v.Info()&types.IsBoolean != 0:
			return map[string]any{"type": "boolean"}
		case v.Info()&types.IsInteger != 0:
			return map[string]any{"type": "integer"}
		case v.Info()&types.IsFloat != 0:
			return map[string]any{"type": "number"}
		case v.Kind() == types.String:
			return map[string]any{"type": "string"}
		default:
			return map[string]any{}
		}
	}
	return map[string]any{}
}
