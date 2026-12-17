package tebex_go_test

import (
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"tebex-plugin-test/funcs"
)

// specOp is one operation read from plugin-api.yaml.
type specOp struct {
	ID        string
	Method    string // upper case
	Path      string
	Security  []map[string][]string // nil when the operation does not override the global security
	HasSecKey bool                  // the operation declares `security` (possibly empty)
	Responses map[string]specResponse
}

type specResponse struct {
	Ref     string
	Content map[string]any
}

type specDoc struct {
	Security   []map[string][]string           `yaml:"security"`
	Paths      map[string]map[string]yaml.Node `yaml:"paths"`
	Components struct {
		Responses       map[string]specResponseYAML `yaml:"responses"`
		SecuritySchemes map[string]map[string]any   `yaml:"securitySchemes"`
	} `yaml:"components"`
}

type specResponseYAML struct {
	Ref     string         `yaml:"$ref"`
	Content map[string]any `yaml:"content"`
}

type specOpYAML struct {
	OperationID string                      `yaml:"operationId"`
	Security    *[]map[string][]string      `yaml:"security"`
	Responses   map[string]specResponseYAML `yaml:"responses"`
}

func specPath() string { return envOr("E2E_SPEC", "../../../plugin-api.yaml") }

// loadSpec parses plugin-api.yaml into its operations.
func loadSpec(t *testing.T) (*specDoc, map[string]specOp) {
	t.Helper()
	b, err := os.ReadFile(specPath())
	if err != nil {
		t.Fatalf("read spec: %v", err)
	}
	var doc specDoc
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatalf("parse spec: %v", err)
	}
	ops := map[string]specOp{}
	for path, item := range doc.Paths {
		for method, node := range item {
			switch method {
			case "get", "post", "put", "delete", "patch":
			default:
				continue // path-level parameters etc.
			}
			var y specOpYAML
			if err := node.Decode(&y); err != nil {
				t.Fatalf("decode %s %s: %v", method, path, err)
			}
			op := specOp{ID: y.OperationID, Method: strings.ToUpper(method), Path: path, Responses: map[string]specResponse{}}
			if y.Security != nil {
				op.HasSecKey = true
				op.Security = *y.Security
			}
			for code, r := range y.Responses {
				if r.Ref != "" {
					name := strings.TrimPrefix(r.Ref, "#/components/responses/")
					r = doc.Components.Responses[name]
					r.Ref = name
				}
				op.Responses[code] = specResponse{Ref: r.Ref, Content: r.Content}
			}
			if _, dup := ops[op.ID]; dup {
				t.Fatalf("duplicate operationId %q", op.ID)
			}
			ops[op.ID] = op
		}
	}
	if len(ops) == 0 {
		t.Fatalf("no operations found in %s", specPath())
	}
	return &doc, ops
}

// TestSpecCoverage fails if any spec operation has no registry entry, any
// registry entry is not in the spec, or the method/path disagree. Static.
func TestSpecCoverage(t *testing.T) {
	covers(t, "SPEC_001")
	_, ops := loadSpec(t)
	registry := funcs.BuildRegistry()

	var untested, stale []string
	for id, op := range ops {
		r, ok := registry[id]
		if !ok {
			untested = append(untested, id)
			continue
		}
		if r.Spec.HttpMethod != op.Method || r.Spec.Endpoint != op.Path {
			t.Errorf("%s: registry has %s %s, spec has %s %s", id, r.Spec.HttpMethod, r.Spec.Endpoint, op.Method, op.Path)
		}
	}
	for id := range registry {
		if _, ok := ops[id]; !ok {
			stale = append(stale, id)
		}
	}
	sort.Strings(untested)
	sort.Strings(stale)
	if len(untested) > 0 {
		t.Errorf("%d spec operation(s) have no test in the registry: %v", len(untested), untested)
	}
	if len(stale) > 0 {
		t.Errorf("%d registry operation(s) are not in the spec (stale tests): %v", len(stale), stale)
	}
}

// TestSpecAuth checks which operations need the secret key and that every
// authenticated operation documents the 403 Error response.
func TestSpecAuth(t *testing.T) {
	covers(t, "SPEC_003")
	doc, ops := loadSpec(t)

	scheme, ok := doc.Components.SecuritySchemes["TebexSecret"]
	if !ok || scheme["type"] != "apiKey" || scheme["in"] != "header" || scheme["name"] != "X-Tebex-Secret" {
		t.Fatalf("TebexSecret must be an apiKey in the X-Tebex-Secret header, got %v", scheme)
	}
	if len(doc.Security) != 1 || doc.Security[0]["TebexSecret"] == nil {
		t.Fatalf("global security must be [TebexSecret], got %v", doc.Security)
	}
	registry := funcs.BuildRegistry()
	for id, op := range ops {
		public := registry[id].Spec.Public()
		if public {
			if !op.HasSecKey || len(op.Security) != 0 {
				t.Errorf("%s (%s %s) must declare `security: []`", id, op.Method, op.Path)
			}
			if _, ok := op.Responses["403"]; ok {
				t.Errorf("%s is public but documents 403", id)
			}
			continue
		}
		if op.HasSecKey {
			t.Errorf("%s overrides security; authenticated operations must use the global TebexSecret", id)
		}
		r, ok := op.Responses["403"]
		if !ok {
			t.Errorf("%s does not document the 403 response", id)
			continue
		}
		if !contentRefs(r.Content, "#/components/schemas/Error") {
			t.Errorf("%s: 403 response is not the Error schema", id)
		}
	}
}

// contentRefs reports whether application/json content references the schema.
func contentRefs(content map[string]any, ref string) bool {
	js, ok := content["application/json"].(map[string]any)
	if !ok {
		return false
	}
	schema, ok := js["schema"].(map[string]any)
	return ok && schema["$ref"] == ref
}

// TestSpecSuccessStatus checks each operation documents exactly one 2xx
// response, that it matches the registry (which mirrors the controllers), and
// that body-less successes have no JSON schema.
func TestSpecSuccessStatus(t *testing.T) {
	covers(t, "SPEC_004")
	_, ops := loadSpec(t)
	registry := funcs.BuildRegistry()
	for id, op := range ops {
		reg, ok := registry[id]
		if !ok {
			continue // reported by TestSpecCoverage
		}
		var success []string
		for code := range op.Responses {
			if strings.HasPrefix(code, "2") {
				success = append(success, code)
			}
		}
		if len(success) != 1 {
			t.Errorf("%s documents %d 2xx responses (%v), want 1", id, len(success), success)
			continue
		}
		if success[0] != strconv.Itoa(reg.Spec.Status) {
			t.Errorf("%s documents %s, the backend returns %d", id, success[0], reg.Spec.Status)
		}
		_, hasJSON := op.Responses[success[0]].Content["application/json"]
		if hasJSON != (reg.Spec.Expected != nil) {
			t.Errorf("%s: documented JSON body = %v, registry expects a model = %v", id, hasJSON, reg.Spec.Expected != nil)
		}
	}
}

// backendRoutes is the route table of TebexStorePlugin routes/api.php at
// upstream/master 8de7f6e, with parameter names replaced by {}. Set
// PLUGIN_BACKEND_ROUTES to the path of a newer routes/api.php to check that this
// snapshot is still current.
var backendRoutes = []string{
	"GET /versions/{}", "GET /ping", "GET /buy/{}",
	"GET /information", "POST /information", "GET /listing", "POST /events", "POST /checkout",
	"GET /payments", "POST /payments", "GET /payments/fields/{}", "PUT /payments/{}",
	"POST /payments/{}/note", "GET /payments/{}", "POST /payment/{}/note", "GET /payment/{}",
	"GET /queue", "GET /queue/offline-commands", "GET /queue/online-commands/{}", "DELETE /queue", "GET /queue/due",
	"POST /analytics/startup", "GET /user/{}",
	"GET /coupons", "POST /coupons", "GET /coupons/{}", "DELETE /coupons/{}/code", "DELETE /coupons/{}",
	"GET /community_goals", "GET /community_goals/{}",
	"GET /gift-cards", "POST /gift-cards", "GET /gift-cards/{}", "PUT /gift-cards/{}", "DELETE /gift-cards/{}", "GET /gift-cards/lookup/{}",
	"GET /bans", "POST /bans", "DELETE /bans/{}",
	"GET /packages", "GET /package/{}", "PUT /package/{}",
	"GET /sales", "GET /player/{}/packages", "POST /discord/invite-links",
}

// excludedRoutes are backend routes deliberately left out of the public spec.
var excludedRoutes = map[string]string{
	"GET /queue/due":             "internal: Discord bot queue, needs the bot key",
	"POST /discord/invite-links": "internal: Discord bot callback",
	"GET /buy/{}":                "browser redirect for short checkout links, not an API call",
	"GET /payment/{}":            "deprecated alias of GET /payments/{transactionId}",
	"POST /payment/{}/note":      "deprecated alias of POST /payments/{transactionId}/note",
}

var paramRe = regexp.MustCompile(`\{[^}]*\}`)

func normRoute(method, path string) string {
	path = strings.SplitN(path, "?", 2)[0] // getPaymentsPaged's ?paged=1 marker
	return strings.ToUpper(method) + " " + paramRe.ReplaceAllString(path, "{}")
}

var phpRouteRe = regexp.MustCompile(`(?:\$api->|Route::)(get|post|put|delete|patch)\(\s*['"]([^'"]+)['"]`)

// TestBackendRoutes checks the spec against the backend route table.
func TestBackendRoutes(t *testing.T) {
	covers(t, "SPEC_002")
	_, ops := loadSpec(t)

	backend := map[string]bool{}
	for _, r := range backendRoutes {
		backend[r] = true
	}
	if p := os.Getenv("PLUGIN_BACKEND_ROUTES"); p != "" {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read PLUGIN_BACKEND_ROUTES: %v", err)
		}
		live := map[string]bool{}
		for _, m := range phpRouteRe.FindAllStringSubmatch(string(b), -1) {
			path := m[2]
			if !strings.HasPrefix(path, "/") {
				path = "/" + path
			}
			live[normRoute(m[1], path)] = true
		}
		for r := range live {
			if !backend[r] {
				t.Errorf("backend route %q is not in the snapshot: update backendRoutes and the spec", r)
			}
		}
		for r := range backend {
			if !live[r] {
				t.Errorf("snapshot route %q is no longer in the backend", r)
			}
		}
	} else {
		t.Log("PLUGIN_BACKEND_ROUTES not set: checking against the committed snapshot only")
	}

	documented := map[string]string{}
	for id, op := range ops {
		documented[normRoute(op.Method, op.Path)] = id
	}
	for r := range backend {
		_, doc := documented[r]
		_, excluded := excludedRoutes[r]
		switch {
		case !doc && !excluded:
			t.Errorf("backend route %q is not documented", r)
		case doc && excluded:
			t.Errorf("backend route %q is documented but listed as excluded", r)
		}
	}
	for r, id := range documented {
		if !backend[r] {
			t.Errorf("%s documents %q, which the backend does not serve", id, r)
		}
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return b
}

func yamlUnmarshal(b []byte, v any) error { return yaml.Unmarshal(b, v) }
