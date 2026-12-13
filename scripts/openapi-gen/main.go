package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

type route struct {
	Service  string
	Method   string
	RawPath  string
	Public   string
	Handler  *types.Func
	Body     *ast.BlockStmt
	Pkg      *packages.Package
	HandlerN string
}

type spec struct {
	OpenAPI    string                    `json:"openapi"`
	Info       map[string]any            `json:"info"`
	Servers    []map[string]string       `json:"servers"`
	Tags       []map[string]string       `json:"tags"`
	Components map[string]any            `json:"components"`
	Paths      map[string]map[string]any `json:"paths"`
	XError     []map[string]string       `json:"x-error-codes,omitempty"`
}

var servicePrefix = map[string]string{
	"stargate":   "/stargate",
	"sphere":     "/sphere",
	"messager":   "/messager",
	"pulsar":     "/pulsar",
	"filesystem": "/drive",
	"metoer":     "/ring",
	"blade":      "",
	"valve":      "/valve",
	"ideask":     "/ideask",
	"flywheel":   "/flywheel",
	"persona":    "/persona",
	"express":    "/express",
	"elecpostal": "/postal",
}

var serviceTitle = map[string]string{
	"stargate":   "Stargate",
	"sphere":     "Sphere",
	"messager":   "Messager",
	"pulsar":     "Pulsar",
	"filesystem": "DysonFS",
	"metoer":     "Metoer",
	"blade":      "Blade",
	"valve":      "Valve",
	"ideask":     "Ideask",
	"flywheel":   "Flywheel",
	"persona":    "Persona",
	"express":    "Express",
	"elecpostal": "ElecPostal",
}

var serviceDesc = map[string]string{
	"stargate":   "Accounts, authentication, wallet, realms, check-in, progression and identity",
	"sphere":     "Posts, publishers, timelines, surveys, stickers, livestreams and ActivityPub",
	"messager":   "Chat rooms, messages, reactions, voice clips and realtime calls",
	"pulsar":     "Playback tracking, scrobbles, lyrics, catalog, collections and Bangumi sync",
	"filesystem": "Files, uploads, storage pools, quota, WebDAV and S3",
	"metoer":     "Notifications and push delivery",
	"blade":      "Gateway, service discovery and websocket",
	"valve":      "Workspaces, members, roles, plans and quotas",
	"ideask":     "Folders, pages, collections, tasks and comments",
	"flywheel":   "End-to-end encrypted blob revisions, retention and audit",
	"persona":    "Agent definitions, conversations, runs and AI billing",
	"express":    "Marketplace products, channels, releases, artifacts and developer portal",
	"elecpostal": "Mailboxes, messages, JMAP and mail settings",
}

// lightbeamServices are hosted by the LightBeam monorepo instead of LightHouse.
// Their gateway prefix is the service name that Blade discovers.
var lightbeamServices = map[string]bool{
	"valve":      true,
	"ideask":     true,
	"flywheel":   true,
	"persona":    true,
	"express":    true,
	"elecpostal": true,
}

var httpMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true, "HEAD": true, "OPTIONS": true, "Any": true,
}

func main() {
	lighthouse := flag.String("lighthouse", "../LightHouse", "path to LightHouse checkout")
	lightbeam := flag.String("lightbeam", "../LightBeam", "path to LightBeam checkout")
	out := flag.String("out", "openapi.json", "output spec")
	servicesFlag := flag.String("services", "stargate,sphere,messager,pulsar,filesystem,metoer,blade", "comma-separated LightHouse services")
	lightbeamServicesFlag := flag.String("lightbeam-services", "valve,ideask,flywheel,persona,express,elecpostal", "comma-separated LightBeam services")
	flag.Parse()

	services := strings.Split(*servicesFlag, ",")
	lightbeamList := strings.Split(*lightbeamServicesFlag, ",")
	s := &spec{
		OpenAPI: "3.0.3",
		Info: map[string]any{
			"title":   "Solar Network API",
			"version": "0.3.0",
			"description": "Generated from the LightHouse and LightBeam route registrations with request/response schemas " +
				"resolved from Go types. Paths are public gateway paths: /<service>/<path> is forwarded " +
				"to the service as /api/<path>. Schemas describe the JSON shape; some endpoints return " +
				"hand-built maps and fall back to a generic object.",
		},
		Servers: []map[string]string{{"url": "https://api.solian.app"}},
		Components: map[string]any{
			"securitySchemes": map[string]any{
				"bearerAuth": map[string]any{"type": "http", "scheme": "bearer"},
			},
			"schemas": map[string]any{},
		},
		Paths: map[string]map[string]any{},
	}

	b := newSchemaBuilder()
	var allRoutes []route
	for _, svc := range services {
		svc = strings.TrimSpace(svc)
		dir := filepath.Join(*lighthouse, "internal", svc)
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", svc, err)
			continue
		}
		routes, err := loadService(dir, svc, svc == "filesystem", b)
		if err != nil {
			fmt.Fprintf(os.Stderr, "load %s: %v\n", svc, err)
			continue
		}
		fmt.Fprintf(os.Stderr, "%s: %d routes\n", svc, len(routes))
		allRoutes = append(allRoutes, routes...)
	}
	for _, svc := range lightbeamList {
		svc = strings.TrimSpace(svc)
		if svc == "" {
			continue
		}
		dir := filepath.Join(*lightbeam, "internal", svc)
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", svc, err)
			continue
		}
		child := svc == "express" || svc == "elecpostal"
		routes, err := loadService(dir, svc, child, b)
		if err != nil {
			fmt.Fprintf(os.Stderr, "load %s: %v\n", svc, err)
			continue
		}
		routes = filterLightbeamRoutes(routes)
		fmt.Fprintf(os.Stderr, "%s: %d routes\n", svc, len(routes))
		allRoutes = append(allRoutes, routes...)
	}

	sort.Slice(allRoutes, func(i, j int) bool {
		if allRoutes[i].Public != allRoutes[j].Public {
			return allRoutes[i].Public < allRoutes[j].Public
		}
		return allRoutes[i].Method < allRoutes[j].Method
	})

	seen := map[string]bool{}
	tagSet := map[string]bool{}
	for _, r := range allRoutes {
		key := r.Method + " " + r.Public
		if seen[key] {
			continue
		}
		seen[key] = true
		tag := serviceTitle[r.Service]
		tagSet[tag] = true
		if s.Paths[r.Public] == nil {
			s.Paths[r.Public] = map[string]any{}
		}
		s.Paths[r.Public][strings.ToLower(r.Method)] = operation(r, b)
	}

	var tags []map[string]string
	for tag := range tagSet {
		tags = append(tags, map[string]string{"name": tag})
	}
	sort.Slice(tags, func(i, j int) bool { return tags[i]["name"] < tags[j]["name"] })
	s.Tags = tags

	s.Components["schemas"].(map[string]any)["Error"] = map[string]any{
		"type":     "object",
		"required": []string{"code", "error"},
		"properties": map[string]any{
			"code":  map[string]any{"type": "string", "example": "VALIDATION_ERROR"},
			"error": map[string]any{"type": "string", "example": "validation failed"},
			"meta":  map[string]any{"type": "object", "additionalProperties": true},
		},
	}
	codes, err := parseErrorCodes(filepath.Join(*lighthouse, "internal", "stargate", "httpserver", "wellknownctl", "errorcodes.go"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error codes: %v\n", err)
	} else {
		s.XError = codes
	}

	schemas := s.Components["schemas"].(map[string]any)
	for name, sch := range b.schemas {
		schemas[name] = sch
	}

	payload, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	payload = append(payload, '\n')
	if err := os.WriteFile(*out, payload, 0o644); err != nil {
		panic(err)
	}
	fmt.Fprintf(os.Stderr, "wrote %s: %d paths, %d schemas, %d error codes\n",
		*out, len(s.Paths), len(b.usedSchemas()), len(codes))
}

func loadService(dir, svc string, offWorkspace bool, b *schemaBuilder) ([]route, error) {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedDeps | packages.NeedImports,
		Dir:   dir,
		Tests: false,
	}
	if offWorkspace {
		cfg.Env = append(os.Environ(), "GOWORK=off")
	}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(os.Stderr, "  %s: %d packages\n", svc, len(pkgs))
	for _, pkg := range pkgs {
		if len(pkg.Errors) > 0 {
			fmt.Fprintf(os.Stderr, "  %s/%s: %d errors: %v\n", svc, pkg.PkgPath, len(pkg.Errors), pkg.Errors[0])
		}
	}
	var out []route
	for _, pkg := range pkgs {
		if pkg.TypesInfo == nil {
			continue
		}
		b.indexPackage(pkg)
	}
	for _, pkg := range pkgs {
		if pkg.TypesInfo == nil {
			continue
		}
		for _, file := range pkg.Syntax {
			routes := scanFile(pkg, file, svc, b)
			out = append(out, routes...)
		}
	}
	return out, nil
}

func scanFile(pkg *packages.Package, file *ast.File, svc string, b *schemaBuilder) []route {
	prefixes := map[string]string{}
	var routes []route

	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			if len(node.Lhs) != 1 || len(node.Rhs) != 1 {
				return true
			}
			id, ok := node.Lhs[0].(*ast.Ident)
			if !ok {
				return true
			}
			if call, ok := node.Rhs[0].(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Group" {
					parent := exprName(sel.X, prefixes)
					if len(call.Args) > 0 {
						if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Kind == 9 {
							prefixes[id.Name] = joinPath(prefixes[parent], strings.Trim(lit.Value, "\""))
						}
					}
					return true
				}
			}
			// alias: x := y
			if rhs, ok := node.Rhs[0].(*ast.Ident); ok {
				if p, ok := prefixes[rhs.Name]; ok {
					prefixes[id.Name] = p
				} else if id.Name == "r" {
					fmt.Fprintf(os.Stderr, "DBG alias r unknown rhs=%q\n", rhs.Name)
				}
			}
			if rhs, ok := node.Rhs[0].(*ast.SelectorExpr); ok {
				if p, ok := prefixes[exprName(rhs, prefixes)]; ok {
					prefixes[id.Name] = p
				}
			}
		case *ast.CallExpr:
			sel, ok := node.Fun.(*ast.SelectorExpr)
			if !ok || !httpMethods[sel.Sel.Name] {
				return true
			}
			if len(node.Args) == 0 {
				return true
			}
			lit, ok := node.Args[0].(*ast.BasicLit)
			if !ok || lit.Kind != 9 {
				return true
			}
			recv := exprName(sel.X, prefixes)
			raw := joinPath(prefixes[recv], strings.Trim(lit.Value, "\""))
			public := publicPath(svc, raw)
			if public == "" {
				return true
			}
			handler, flit, hname := handlerOf(pkg, node)
			methods := []string{sel.Sel.Name}
			if sel.Sel.Name == "Any" {
				methods = []string{"GET", "POST"}
			}
			var body *ast.BlockStmt
			if flit != nil {
				body = flit.Body
			} else if handler != nil {
				if info, ok := b.funcs[handler]; ok {
					body = info.decl.Body
				}
			}
			for _, m := range methods {
				routes = append(routes, route{Service: svc, Method: m, RawPath: raw, Public: public, Handler: handler, Body: body, Pkg: pkg, HandlerN: hname})
			}
		}
		return true
	})
	return routes
}

func exprName(e ast.Expr, prefixes map[string]string) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.SelectorExpr:
		return exprName(v.X, prefixes) + "." + v.Sel.Name
	}
	return ""
}

func joinPath(base, p string) string {
	var out string
	if base == "" {
		out = p
	} else if p == "" {
		out = base
	} else {
		out = strings.TrimSuffix(base, "/") + "/" + strings.TrimPrefix(p, "/")
	}
	if out == "" {
		return "/"
	}
	if !strings.HasPrefix(out, "/") {
		out = "/" + out
	}
	return out
}

func handlerOf(pkg *packages.Package, call *ast.CallExpr) (*types.Func, *ast.FuncLit, string) {
	for i := len(call.Args) - 1; i >= 0; i-- {
		if handler, flit, name := handlerFromExpr(pkg, call.Args[i], 0); handler != nil || flit != nil {
			return handler, flit, name
		}
	}
	return nil, nil, ""
}

func handlerFromExpr(pkg *packages.Package, expr ast.Expr, depth int) (*types.Func, *ast.FuncLit, string) {
	if depth > 4 {
		return nil, nil, ""
	}
	switch a := expr.(type) {
	case *ast.FuncLit:
		return nil, a, ""
	case *ast.Ident:
		if obj, ok := pkg.TypesInfo.Uses[a].(*types.Func); ok {
			if flit := factoryHandler(pkg, obj, 0); flit != nil {
				return nil, flit, obj.Name()
			}
			return obj, nil, obj.Name()
		}
	case *ast.SelectorExpr:
		if obj, ok := pkg.TypesInfo.Uses[a.Sel].(*types.Func); ok {
			if flit := factoryHandler(pkg, obj, 0); flit != nil {
				return nil, flit, obj.Name()
			}
			return obj, nil, obj.Name()
		}
	case *ast.CallExpr:
		if fn, ok := calleeFunc(pkg, a.Fun); ok {
			if flit := factoryHandler(pkg, fn, 0); flit != nil {
				return nil, flit, fn.Name()
			}
		}
		// A middleware wrapper such as `authed(permission, handler)...` keeps
		// the real handler in its arguments.
		for i := len(a.Args) - 1; i >= 0; i-- {
			if handler, flit, name := handlerFromExpr(pkg, a.Args[i], depth+1); handler != nil || flit != nil {
				return handler, flit, name
			}
		}
	}
	return nil, nil, ""
}

var funcDecls = map[*types.Func]*ast.FuncDecl{}

func funcDecl(pkg *packages.Package, fn *types.Func) *ast.FuncDecl {
	if decl, ok := funcDecls[fn]; ok {
		return decl
	}
	var found *ast.FuncDecl
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Name == nil {
				continue
			}
			if pkg.TypesInfo.Defs[fd.Name] == fn {
				found = fd
				break
			}
		}
		if found != nil {
			break
		}
	}
	funcDecls[fn] = found
	return found
}

// factoryHandler resolves `listThings(deps)` style route arguments to the
// gin.HandlerFunc closure the factory returns.
func factoryHandler(pkg *packages.Package, fn *types.Func, depth int) *ast.FuncLit {
	if fn == nil || depth > 4 {
		return nil
	}
	decl := funcDecl(pkg, fn)
	if decl == nil || decl.Body == nil {
		return nil
	}
	var found *ast.FuncLit
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		if found != nil {
			return false
		}
		ret, ok := n.(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			return true
		}
		switch result := ret.Results[0].(type) {
		case *ast.FuncLit:
			found = result
		case *ast.CallExpr:
			if callee, ok := calleeFunc(pkg, result.Fun); ok {
				found = factoryHandler(pkg, callee, depth+1)
			}
		}
		return found == nil
	})
	return found
}

func calleeFunc(pkg *packages.Package, expr ast.Expr) (*types.Func, bool) {
	switch e := expr.(type) {
	case *ast.Ident:
		fn, ok := pkg.TypesInfo.Uses[e].(*types.Func)
		return fn, ok
	case *ast.SelectorExpr:
		fn, ok := pkg.TypesInfo.Uses[e.Sel].(*types.Func)
		return fn, ok
	}
	return nil, false
}

var paramRe = regexp.MustCompile(`:([A-Za-z_][A-Za-z0-9_]*)`)

func filterLightbeamRoutes(routes []route) []route {
	out := routes[:0]
	for _, r := range routes {
		if isInfrastructurePath(r.RawPath) {
			continue
		}
		out = append(out, r)
	}
	return out
}

// isInfrastructurePath drops process-level routes that are not part of the
// public API: health probes, module discovery and static roots.
func isInfrastructurePath(raw string) bool {
	switch raw {
	case "/", "/health", "/healthz", "/alive", "/ready", "/metrics":
		return true
	}
	return raw == "/api/modules" || strings.HasPrefix(raw, "/api/modules/") || strings.HasPrefix(raw, "/swagger")
}

func publicPath(service, raw string) string {
	if !strings.HasPrefix(raw, "/") || strings.Contains(raw, "*") {
		return ""
	}
	if lightbeamServices[service] {
		path := raw
		if path == "/api" {
			path = "/"
		} else if strings.HasPrefix(path, "/api/") {
			path = strings.TrimPrefix(path, "/api")
		}
		return paramRe.ReplaceAllString(servicePrefix[service]+path, `{$1}`)
	}
	path := raw
	if strings.HasPrefix(path, "/api/activitypub") {
		path = strings.TrimPrefix(path, "/api")
	} else if strings.HasPrefix(path, "/api") {
		path = strings.TrimPrefix(path, "/api")
		if path == "" {
			path = "/"
		}
	}
	if strings.HasPrefix(path, "/fediverse/.well-known/webfinger") {
		path = "/.well-known/webfinger"
	}
	if strings.HasPrefix(path, "/.well-known") {
		return paramRe.ReplaceAllString(path, `{$1}`)
	}
	if service == "sphere" && strings.HasPrefix(path, "/activitypub") {
		return paramRe.ReplaceAllString(path, `{$1}`)
	}
	if service == "pulsar" && (path == "/share" || strings.HasPrefix(path, "/share/") || strings.HasPrefix(path, "/m/")) {
		return paramRe.ReplaceAllString(path, `{$1}`)
	}
	prefix := servicePrefix[service]
	return paramRe.ReplaceAllString(prefix+path, `{$1}`)
}

func operation(r route, b *schemaBuilder) map[string]any {
	op := map[string]any{
		"tags":        []string{serviceTitle[r.Service]},
		"summary":     summary(r),
		"operationId": operationID(r),
		"parameters":  pathParams(r.Public),
		"responses":   responses(r, b),
		"security":    []map[string][]string{{"bearerAuth": {}}},
	}
	if r.Method == "POST" || r.Method == "PUT" || r.Method == "PATCH" {
		var schema map[string]any
		if r.Handler != nil {
			schema = b.requestSchema(r.Handler)
		} else {
			schema = b.requestSchemaBody(r.Pkg, r.Body)
		}
		if len(schema) > 0 {
			op["requestBody"] = map[string]any{"content": map[string]any{"application/json": map[string]any{"schema": schema}}}
		} else if strings.Contains(r.Public, "upload") || strings.Contains(r.Public, "import") {
			op["requestBody"] = map[string]any{
				"content": map[string]any{"multipart/form-data": map[string]any{"schema": map[string]any{"type": "object", "additionalProperties": true}}},
			}
		}
	}
	return op
}

func summary(r route) string {
	if r.HandlerN != "" {
		return humanize(r.HandlerN)
	}
	if lightbeamServices[r.Service] {
		return lightbeamSummary(r)
	}
	return strings.Title(strings.ToLower(r.Method)) + " " + r.Public
}

var commandSegments = map[string]bool{
	"read": true, "unread": true, "read-all": true, "star": true, "unstar": true,
	"move": true, "resend": true, "trash": true, "spam": true, "not-spam": true,
	"publish": true, "yank": true, "subscribe": true, "unsubscribe": true,
	"refresh": true, "rotate": true, "approve": true, "decline": true,
	"invite": true, "redeliver": true, "retry": true, "settle": true,
	"check": true, "search": true, "query": true, "compact": true,
	"connect": true, "logout": true, "login": true, "start": true,
	"complete": true, "scan": true, "generate": true, "download": true,
	"upload": true, "import": true, "export": true, "verify": true,
	"confirm": true, "cancel": true, "archive": true, "restore": true,
	"duplicate": true, "close": true, "open": true, "enable": true,
	"disable": true, "assign-bundled": true, "unassign-bundled": true,
	"reassign-bundled": true, "enroll": true,
}

// lightbeamSummary builds a readable fallback for the many LightBeam handlers
// registered as inline closures, which have no named function to humanize.
func lightbeamSummary(r route) string {
	segments := strings.Split(strings.Trim(r.Public, "/"), "/")
	prefix := strings.TrimPrefix(servicePrefix[r.Service], "/")
	label := prefix
	for _, seg := range segments {
		if strings.HasPrefix(seg, "{") || seg == prefix {
			continue
		}
		label = seg
	}
	for _, seg := range segments {
		if commandSegments[seg] {
			label = seg
			break
		}
	}
	label = strings.NewReplacer("-", " ", "_", " ").Replace(label)
	if label == "" {
		label = r.Public
	}
	if commandSegments[strings.ReplaceAll(label, " ", "-")] {
		return strings.ToUpper(label[:1]) + label[1:]
	}
	verb := map[string]string{
		"GET": "Get", "POST": "Create", "PUT": "Update", "PATCH": "Update",
		"DELETE": "Delete", "HEAD": "Inspect", "OPTIONS": "Inspect",
	}[r.Method]
	if verb == "" {
		verb = strings.Title(strings.ToLower(r.Method))
	}
	return verb + " " + label
}

func humanize(name string) string {
	name = strings.TrimPrefix(name, "handle")
	var out []rune
	for i, r := range name {
		if i > 0 && r >= 'A' && r <= 'Z' {
			out = append(out, ' ')
		}
		out = append(out, r)
	}
	s := strings.TrimSpace(string(out))
	if s == "" {
		return name
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func operationID(r route) string {
	base := r.Method + "_" + r.Public
	if r.HandlerN != "" {
		base = r.HandlerN + "_" + r.Method + "_" + r.Public
	}
	id := regexp.MustCompile(`[^A-Za-z0-9]+`).ReplaceAllString(base+"_"+r.Public, "_")
	return strings.Trim(id, "_")
}

func pathParams(path string) []map[string]any {
	out := []map[string]any{}
	for _, m := range regexp.MustCompile(`\{([^}]+)\}`).FindAllStringSubmatch(path, -1) {
		out = append(out, map[string]any{
			"name": m[1], "in": "path", "required": true, "schema": map[string]any{"type": "string"},
		})
	}
	return out
}

func responses(r route, b *schemaBuilder) map[string]any {
	ok := map[string]any{"description": "OK"}
	var schema map[string]any
	if r.Handler != nil {
		schema = b.responseSchema(r.Handler)
	} else {
		schema = b.responseSchemaBody(r.Pkg, r.Body)
	}
	if len(schema) > 0 {
		ok["content"] = map[string]any{"application/json": map[string]any{"schema": schema}}
	}
	errRef := map[string]any{"$ref": "#/components/schemas/Error"}
	errResp := func(desc string) map[string]any {
		return map[string]any{"description": desc, "content": map[string]any{"application/json": map[string]any{"schema": errRef}}}
	}
	return map[string]any{
		"200": ok,
		"400": errResp("Bad request"),
		"401": errResp("Authentication required"),
		"403": errResp("Permission denied"),
		"404": errResp("Not found"),
		"409": errResp("Conflict"),
		"423": errResp("Locked (captcha or elevation required)"),
		"429": errResp("Rate limited"),
	}
}

// ---- error codes ----

var (
	codeRe     = regexp.MustCompile(`\{Code:\s*"([^"]+)",\s*Name:\s*"([^"]+)"\}`)
	categoryRe = regexp.MustCompile(`\{Category:\s*"([^"]+)"`)
)

func parseErrorCodes(path string) ([]map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []map[string]string
	category := "Generic"
	// Track categories by line: a Category line switches the current category.
	for _, line := range strings.Split(string(data), "\n") {
		if m := categoryRe.FindStringSubmatch(line); m != nil {
			category = m[1]
		}
		for _, m := range codeRe.FindAllStringSubmatch(line, -1) {
			out = append(out, map[string]string{"code": m[1], "name": m[2], "category": category})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["code"] < out[j]["code"] })
	return out, nil
}
