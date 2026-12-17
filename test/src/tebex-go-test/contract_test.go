package tebex_go_test

// Contract tests: every operation runs through the gen SDK against an
// in-process fake of the Plugin API that answers with the backend-shaped
// fixtures in fixtures_test.go. They need no network and run under -short.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	TebexPlugin "github.com/tebexio/TebexPlugin"

	"tebex-plugin-test/funcs"
)

const fakeSecret = "contract-test-secret"

func itoa(n int) string { return strconv.Itoa(n) }

// recordedRequest is what the fake API received.
type recordedRequest struct {
	method string
	path   string
	query  url.Values
	header http.Header
	body   []byte
}

// fakeAPI answers every request with the configured fixture, after checking the
// secret key the way AuthenticationMiddleware does.
type fakeAPI struct {
	mu   sync.Mutex
	last *recordedRequest
	resp fixture
}

func isPublicPath(p string) bool { return p == "/ping" || strings.HasPrefix(p, "/versions/") }

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.last = &recordedRequest{method: r.Method, path: r.URL.Path, query: r.URL.Query(), header: r.Header.Clone(), body: body}
	resp := f.resp
	f.mu.Unlock()

	if !isPublicPath(r.URL.Path) && r.Header.Get("X-Tebex-Secret") != fakeSecret {
		resp = errorBody(403, "No server could be found with the specified secret key.")
	}
	ct := resp.ct
	if ct == "" {
		ct = "application/json"
	}
	w.Header().Set("Content-Type", ct)
	w.WriteHeader(resp.status)
	_, _ = io.WriteString(w, resp.body)
}

func (f *fakeAPI) respond(fx fixture) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.resp = fx
	f.last = nil
}

func (f *fakeAPI) lastRequest() *recordedRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.last
}

// contractVars are the path/body variables used against the fake API.
func contractVars() map[string]string {
	return map[string]string{
		"platform":        "bukkit",
		"packageId":       "6276316",
		"playerId":        "1",
		"transactionId":   "tbx-26929122a56954-ab1d16",
		"usernameId":      "76561198000000000",
		"username":        "TebexDev",
		"couponId":        "123",
		"couponCode":      "SUMMER10",
		"giftCardId":      "55",
		"giftCardCode":    "0000123456789012",
		"communityGoalId": "7",
		"commandIds":      "1,2",
		"from":            "2025-01-01",
		"packageFilter":   "6276316,6276317",
		"banUser":         "TebexDev",
	}
}

// newSDK builds a gen SDK client for baseURL with the given secret (none when
// empty), behind the capturing transport.
func newSDK(baseURL, secret string) (*TebexPlugin.APIClient, *capturingTransport, context.Context) {
	transport := newCapturingTransport()
	cfg := TebexPlugin.NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: transport}
	cfg.Servers = TebexPlugin.ServerConfigurations{{URL: baseURL}}
	ctx := context.Background()
	if secret != "" {
		ctx = context.WithValue(ctx, TebexPlugin.ContextAPIKeys, map[string]TebexPlugin.APIKey{"TebexSecret": {Key: secret}})
	}
	return TebexPlugin.NewAPIClient(cfg), transport, ctx
}

// startFake starts the fake API and returns it with an SDK client using fakeSecret.
func startFake(t *testing.T) (*fakeAPI, *TebexPlugin.APIClient, *capturingTransport, context.Context) {
	t.Helper()
	fake := &fakeAPI{}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	client, transport, ctx := newSDK(srv.URL, fakeSecret)
	return fake, client, transport, ctx
}

// sortedOps returns the registry in a stable order.
func sortedOps() []funcs.SdkOperation {
	reg := funcs.BuildRegistry()
	ops := make([]funcs.SdkOperation, 0, len(reg))
	for _, op := range reg {
		ops = append(ops, op)
	}
	sort.Slice(ops, func(i, j int) bool { return ops[i].OperationId < ops[j].OperationId })
	return ops
}

// runFixture invokes op against the fake answering with fx and checks the SDK
// decoded it and the raw keys match the SDK model.
func runFixture(t *testing.T, op funcs.SdkOperation, fx fixture) {
	t.Helper()
	fake, client, _, ctx := startFake(t)
	fake.respond(fx)
	err := op.Do(ctx, client, funcs.NewVarStore(contractVars()))
	if fake.lastRequest() == nil {
		t.Fatalf("request not sent: %v", err)
	}
	if fx.status != op.Spec.Status {
		t.Fatalf("fixture status %d, registry documents %d", fx.status, op.Spec.Status)
	}
	if err != nil {
		t.Fatalf("gen SDK failed on the backend's %d response: %v\nbody: %s", fx.status, err, snippet([]byte(fx.body)))
	}
	d := diffKeys(op.Spec.Expected, []byte(fx.body), true)
	if len(d.missing) > 0 {
		t.Errorf("required keys missing from the backend response: %s", strings.Join(d.missing, ", "))
	}
	if len(d.extra) > 0 {
		t.Errorf("backend keys not in the spec: %s", strings.Join(d.extra, ", "))
	}
}

// TestContractDecode runs the base fixture of every operation.
func TestContractDecode(t *testing.T) {
	covers(t, "DECODE_001")
	for _, op := range sortedOps() {
		op := op
		t.Run(op.OperationId, func(t *testing.T) {
			fxs := fixtures[op.OperationId]
			if len(fxs) == 0 {
				t.Fatalf("no backend fixture for %s", op.OperationId)
			}
			runFixture(t, op, fxs[0])
		})
	}
}

// variantForms lists, per DECODE_002-004 case, an operation and a fragment its
// alternative fixtures must contain, so the variants provably include each form.
var variantForms = []struct {
	req, op, contains string
}{
	{"DECODE_002", "getListing", `"image": false`},
	{"DECODE_002", "getListing", `"image": "https://`},
	{"DECODE_002", "getListing", `"gui_item": 54`},
	{"DECODE_002", "getListing", `"gui_item": 339`},
	{"DECODE_002", "getListing", `"gui_item": "CHEST"`},
	{"DECODE_002", "getPackages", `"create_giftcard": false`},
	{"DECODE_002", "getPackages", `"create_giftcard": 5.5`},
	{"DECODE_002", "getPackages", `"image": false`},
	{"DECODE_002", "getPaymentFields", `"id": "price"`},
	{"DECODE_002", "getPaymentFields", `"id": 5`},
	{"DECODE_002", "getPaymentFields", `"options": false`},
	{"DECODE_002", "getPaymentFields", `"options": [`},
	{"DECODE_002", "getPaymentFields", `"textValidation": false`},
	{"DECODE_002", "getPaymentFields", `"textValidation": {`},
	{"DECODE_002", "getPaymentFields", `"rules": []`},
	{"DECODE_002", "getPaymentFields", `"rules": {`},
	{"DECODE_002", "getPlayerLookup", `"purchaseTotals": []`},
	{"DECODE_002", "getPlayerLookup", `"purchaseTotals": {`},
	{"DECODE_002", "getGiftCards", `"links": []`},
	{"DECODE_002", "getGiftCards", `"links": {`},
	{"DECODE_003", "getDuePlayers", `"uuid": null`},
	{"DECODE_003", "getOfflineCommands", `"uuid": null`},
	{"DECODE_003", "getOfflineCommands", `"meta": null`},
	{"DECODE_003", "getOfflineCommands", `"payment": null, "package": null`},
	{"DECODE_003", "getOnlineCommands", `"meta": null`},
	{"DECODE_003", "getOnlineCommands", `"payment": null, "package": null`},
	{"DECODE_003", "getPayments", `"uuid": null`},
	{"DECODE_003", "getPayments", `"creator_code": null`},
	{"DECODE_003", "getPaymentsPaged", `"from": null`},
	{"DECODE_003", "getPaymentsPaged", `"to": null`},
	{"DECODE_003", "getPaymentsPaged", `"next_page_url": null`},
	{"DECODE_003", "getPaymentsPaged", `"prev_page_url": null`},
	{"DECODE_003", "getGiftCards", `"expires_at": null`},
	{"DECODE_003", "createCheckoutUrl", `"ident": null`},
	{"DECODE_003", "getPackages", `"category": {"id": null`},
	{"DECODE_003", "getPackages", `"show_until": null`},
	{"DECODE_003", "getCommunityGoals", `"image": null`},
	{"DECODE_003", "getCommunityGoals", `"last_achieved": null`},
	{"DECODE_004", "getPackages", `"description"`},
	{"DECODE_004", "getBans", `"ip": "203.0.113.7", "reason": ""}`},
	{"DECODE_004", "getGiftCards", `{"data": [` + giftCard},
	{"DECODE_004", "getPaymentsPaged", `"to": 26}`},
}

// TestContractVariants runs every fixture (base and alternatives), and checks
// the fixtures include each alternative JSON type, null and absent key that
// DECODE_002-004 name.
func TestContractVariants(t *testing.T) {
	covers(t, "DECODE_002", "DECODE_003", "DECODE_004")
	for _, f := range variantForms {
		found := false
		for _, fx := range fixtures[f.op] {
			if strings.Contains(fx.body, f.contains) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no %s fixture contains %s", f.req, f.op, f.contains)
		}
	}
	// The absent-key forms: the fixture must really leave the key out.
	mustLack := []struct{ op, key string }{
		{"getPackage", `"description"`},              // packagePlain
		{"getPaymentsPaged", `"total"`},              // simple
		{"getGiftCards", `"meta"`},                   // unpaginated
		{"createBan", `"user"`},                      // IP ban
		{"getPaymentFields", `"usernameValidation"`}, // no fields
	}
	for _, m := range mustLack {
		lacking := false
		for _, fx := range fixtures[m.op] {
			if fx.status/100 == 2 && strings.TrimSpace(fx.body) != "" && !strings.Contains(fx.body, m.key) {
				lacking = true
			}
		}
		if !lacking {
			t.Errorf("DECODE_004: every %s fixture contains %s", m.op, m.key)
		}
	}

	for _, op := range sortedOps() {
		for _, fx := range fixtures[op.OperationId] {
			op, fx := op, fx
			t.Run(op.OperationId+"/"+fx.name, func(t *testing.T) { runFixture(t, op, fx) })
		}
	}
}

// mutate applies a contract break to the first object in a JSON body (the top
// object, or the first element of a top-level array).
func mutate(t *testing.T, body string, edit func(m map[string]any)) string {
	t.Helper()
	var top any
	if err := json.Unmarshal([]byte(body), &top); err != nil {
		t.Fatalf("fixture is not JSON: %v", err)
	}
	switch v := top.(type) {
	case map[string]any:
		edit(v)
	case []any:
		m, ok := v[0].(map[string]any)
		if !ok {
			t.Fatalf("first array element is not an object")
		}
		edit(m)
	}
	b, _ := json.Marshal(top)
	return string(b)
}

// requiredTypedKey returns a required key of model whose Go type is not
// interface{} (so a wrong JSON type must fail), and a value of the wrong type.
func requiredTypedKey(model any) (string, any, bool) {
	keys := jsonKeys(reflect.TypeOf(model))
	names := make([]string, 0, len(keys))
	for n := range keys {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		meta := keys[n]
		if meta.optional || meta.typ.Kind() == reflect.Interface {
			continue
		}
		switch meta.typ.Kind() {
		case reflect.String:
			return n, 12345, true
		case reflect.Struct, reflect.Map, reflect.Slice, reflect.Bool,
			reflect.Int, reflect.Int32, reflect.Int64, reflect.Float32, reflect.Float64:
			if strings.HasPrefix(meta.typ.Name(), "Nullable") {
				return n, []any{"wrong"}, true
			}
			return n, "wrong type", true
		}
	}
	return "", nil, false
}

// TestContractRejects proves the decode checks have teeth: for every operation
// with a JSON body, removing a required key, adding an undocumented key, or
// sending a wrong JSON type makes the gen SDK return an error.
func TestContractRejects(t *testing.T) {
	covers(t, "DECODE_005")
	for _, op := range sortedOps() {
		if op.Spec.Expected == nil {
			continue
		}
		op := op
		base := fixtures[op.OperationId][0]
		required := []string{}
		for n, meta := range jsonKeys(reflect.TypeOf(op.Spec.Expected)) {
			if !meta.optional {
				required = append(required, n)
			}
		}
		sort.Strings(required)
		if len(required) == 0 {
			t.Errorf("%s: model has no required keys to remove", op.OperationId)
			continue
		}
		wrongKey, wrongVal, hasTyped := requiredTypedKey(op.Spec.Expected)
		cases := map[string]string{
			"missing " + required[0]: mutate(t, base.body, func(m map[string]any) { delete(m, required[0]) }),
			"undocumented key":       mutate(t, base.body, func(m map[string]any) { m["undocumented_key"] = 1 }),
		}
		if hasTyped {
			cases["wrong type for "+wrongKey] = mutate(t, base.body, func(m map[string]any) { m[wrongKey] = wrongVal })
		}
		for name, body := range cases {
			name, body := name, body
			t.Run(op.OperationId+"/"+name, func(t *testing.T) {
				if strings.HasPrefix(strings.TrimSpace(base.body), "[") && strings.TrimSpace(base.body) == "[]" {
					t.Skip("empty array fixture")
				}
				fake, client, _, ctx := startFake(t)
				fake.respond(fixture{name: name, status: base.status, body: body})
				err := op.Do(ctx, client, funcs.NewVarStore(contractVars()))
				if err == nil {
					t.Fatalf("gen SDK accepted a broken response: %s", snippet([]byte(body)))
				}
			})
		}
	}
}

// wantRequest is the request the backend route expects for an operation.
type wantRequest struct {
	path     string
	query    url.Values
	bodyKeys []string // sorted keys the SDK sends; nil for no JSON body
	array    bool     // the body is a JSON array (keys are of its elements)
	header   map[string]string
}

var wantRequests = map[string]wantRequest{
	"ping":                   {path: "/ping"},
	"getLatestPluginVersion": {path: "/versions/bukkit"},
	"getWebstoreInfo":        {path: "/information"},
	"setServerInformation":   {path: "/information", bodyKeys: []string{}},
	"sendStartupAnalytics":   {path: "/analytics/startup", bodyKeys: []string{}},
	"getDuePlayers":          {path: "/queue", query: url.Values{"from": {"2025-01-01"}}},
	"getOfflineCommands":     {path: "/queue/offline-commands"},
	"getOnlineCommands":      {path: "/queue/online-commands/1"},
	"deleteCommands":         {path: "/queue", bodyKeys: []string{"ids"}},
	"getListing":             {path: "/listing"},
	"getPackages":            {path: "/packages", query: url.Values{"verbose": {"true"}}},
	"getPackage":             {path: "/package/6276316"},
	"updatePackage":          {path: "/package/6276316", bodyKeys: []string{"disabled", "name", "price"}},
	"createCheckoutUrl":      {path: "/checkout", bodyKeys: []string{"package_id", "username"}},
	"getPayments":            {path: "/payments", query: url.Values{"limit": {"10"}}},
	"getPaymentsPaged":       {path: "/payments", query: url.Values{"paged": {"1"}, "page": {"1"}, "simple": {"false"}}},
	"getPaymentFields":       {path: "/payments/fields/6276316"},
	"getPayment":             {path: "/payments/tbx-26929122a56954-ab1d16"},
	"createPayment":          {path: "/payments", bodyKeys: []string{"ign", "note", "packages", "price"}},
	"updatePayment":          {path: "/payments/tbx-26929122a56954-ab1d16", bodyKeys: []string{"status", "username"}},
	"addPaymentNote":         {path: "/payments/tbx-26929122a56954-ab1d16/note", bodyKeys: []string{"note"}},
	"getPlayerLookup":        {path: "/user/76561198000000000"},
	"getPlayerPackages":      {path: "/player/76561198000000000/packages", query: url.Values{"package": {"6276316,6276317"}}},
	"sendEvents":             {path: "/events", array: true, bodyKeys: []string{"event_date", "event_type", "ip", "username_id"}},
	"getCoupons":             {path: "/coupons", query: url.Values{"page": {"1"}}},
	"getCoupon":              {path: "/coupons/123"},
	"createCoupon": {path: "/coupons", bodyKeys: []string{"basket_type", "code", "discount_amount", "discount_application_method",
		"discount_percentage", "discount_type", "effective_on", "expire_limit", "expire_never", "minimum", "note", "redeem_limit",
		"redeem_unlimited", "start_date"}},
	"deleteCoupon":       {path: "/coupons/123"},
	"deleteCouponByCode": {path: "/coupons/SUMMER10/code"},
	"getGiftCards":       {path: "/gift-cards", query: url.Values{"paginated": {"true"}, "page": {"1"}}},
	"getGiftCard":        {path: "/gift-cards/55"},
	"lookupGiftCard":     {path: "/gift-cards/lookup/0000123456789012"},
	"createGiftCard":     {path: "/gift-cards", bodyKeys: []string{"amount", "expires_at", "note"}},
	"topUpGiftCard":      {path: "/gift-cards/55", bodyKeys: []string{"amount"}},
	"voidGiftCard":       {path: "/gift-cards/55"},
	"getBans":            {path: "/bans"},
	"createBan":          {path: "/bans", bodyKeys: []string{"ip", "reason", "user"}},
	"deleteBan":          {path: "/bans/TebexDev"},
	"getSales":           {path: "/sales"},
	"getCommunityGoals":  {path: "/community_goals"},
	"getCommunityGoal":   {path: "/community_goals/7"},
}

// backendBodyKeys are the request keys each controller reads (via
// $request->get/json/input), from the TebexStorePlugin source. Operations with
// a free-form body (setServerInformation, sendStartupAnalytics) are absent.
var backendBodyKeys = map[string][]string{
	"deleteCommands":    {"ids"},
	"updatePackage":     {"name", "price", "disabled"},
	"createCheckoutUrl": {"package_id", "category_id", "username", "username_id"},
	"createPayment":     {"username_id", "ign", "price", "packages", "note"},
	"createPayment[]":   {"id", "options"}, // packages[] items
	"updatePayment":     {"username", "status"},
	"addPaymentNote":    {"note"},
	"sendEvents[]":      {"username_id", "event_type", "event_date", "ip"},
	"createCoupon": {"code", "effective_on", "packages", "categories", "discount_type", "discount_percentage",
		"discount_amount", "expire_type", "expire_limit", "start_date", "expire_date", "basket_type", "minimum",
		"redeem_limit", "discount_application_method", "redeem_unlimited", "expire_never", "note", "username"},
	"createGiftCard": {"amount", "note", "expires_at"},
	"topUpGiftCard":  {"amount"},
	"createBan":      {"user", "ip", "reason"},
}

func subset(keys, allowed []string) []string {
	ok := map[string]bool{}
	for _, k := range allowed {
		ok[k] = true
	}
	var bad []string
	for _, k := range keys {
		if !ok[k] {
			bad = append(bad, k)
		}
	}
	return bad
}

func objectKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// TestContractRequests checks the method, path, query, headers, secret and body
// keys of every request the gen SDK sends.
func TestContractRequests(t *testing.T) {
	covers(t, "REQ_001", "REQ_002", "REQ_003", "AUTH_001")
	for _, op := range sortedOps() {
		op := op
		t.Run(op.OperationId, func(t *testing.T) {
			want, ok := wantRequests[op.OperationId]
			if !ok {
				t.Fatalf("no expected request for %s", op.OperationId)
			}
			fake, client, _, ctx := startFake(t)
			fake.respond(fixtures[op.OperationId][0])
			_ = op.Do(ctx, client, funcs.NewVarStore(contractVars()))
			got := fake.lastRequest()
			if got == nil {
				t.Fatal("request not sent")
			}

			// REQ_001
			if got.method != op.Spec.HttpMethod || got.path != want.path {
				t.Errorf("sent %s %s, backend route is %s %s", got.method, got.path, op.Spec.HttpMethod, want.path)
			}
			// REQ_002
			wantQuery := want.query
			if wantQuery == nil {
				wantQuery = url.Values{}
			}
			if !reflect.DeepEqual(got.query, wantQuery) {
				t.Errorf("query %v, want %v", got.query, wantQuery)
			}
			for h, v := range want.header {
				if got.header.Get(h) != v {
					t.Errorf("header %s = %q, want %q", h, got.header.Get(h), v)
				}
			}
			// AUTH_001
			secret := got.header.Get("X-Tebex-Secret")
			if op.Spec.Public() && secret != "" {
				t.Errorf("public operation sent X-Tebex-Secret")
			}
			if !op.Spec.Public() && secret != fakeSecret {
				t.Errorf("X-Tebex-Secret = %q, want the configured secret", secret)
			}
			// REQ_003
			if want.bodyKeys == nil {
				if len(strings.TrimSpace(string(got.body))) != 0 {
					t.Errorf("sent a body %s, the route reads none", got.body)
				}
				return
			}
			if ct := got.header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				t.Errorf("Content-Type %q, want application/json", ct)
			}
			var obj map[string]any
			if want.array {
				var arr []map[string]any
				if err := json.Unmarshal(got.body, &arr); err != nil || len(arr) == 0 {
					t.Fatalf("body is not a non-empty JSON array of objects: %s", got.body)
				}
				obj = arr[0]
			} else if err := json.Unmarshal(got.body, &obj); err != nil {
				t.Fatalf("body is not a JSON object: %s", got.body)
			}
			keys := objectKeys(obj)
			if !reflect.DeepEqual(keys, append([]string{}, want.bodyKeys...)) && !(len(keys) == 0 && len(want.bodyKeys) == 0) {
				t.Errorf("body keys %v, want %v", keys, want.bodyKeys)
			}
			allowedKey := op.OperationId
			if want.array {
				allowedKey += "[]"
			}
			if allowed, ok := backendBodyKeys[allowedKey]; ok {
				if bad := subset(keys, allowed); len(bad) > 0 {
					t.Errorf("sent keys the controller does not read: %v", bad)
				}
			}
			if op.OperationId == "createPayment" {
				pkgs, _ := obj["packages"].([]any)
				if len(pkgs) == 0 {
					t.Fatalf("packages is empty")
				}
				pkg, _ := pkgs[0].(map[string]any)
				if bad := subset(objectKeys(pkg), backendBodyKeys["createPayment[]"]); len(bad) > 0 {
					t.Errorf("packages[] has keys the controller does not read: %v", bad)
				}
				if _, ok := pkg["id"]; !ok {
					t.Errorf("packages[] has no id")
				}
			}
			if op.OperationId == "deleteCommands" {
				ids, ok := obj["ids"].([]any)
				if !ok || len(ids) != 2 || ids[0] != float64(1) {
					t.Errorf("ids = %v, want [1 2]", obj["ids"])
				}
			}
		})
	}
}

// schemaProps resolves a request schema ($ref or inline, arrays to their items)
// to its property names.
func schemaProps(doc map[string]any, schema map[string]any) (props []string, items map[string]any) {
	for {
		if ref, ok := schema["$ref"].(string); ok {
			name := strings.TrimPrefix(ref, "#/components/schemas/")
			schema = doc["components"].(map[string]any)["schemas"].(map[string]any)[name].(map[string]any)
			continue
		}
		if schema["type"] == "array" {
			schema = schema["items"].(map[string]any)
			continue
		}
		break
	}
	p, _ := schema["properties"].(map[string]any)
	for k := range p {
		props = append(props, k)
	}
	sort.Strings(props)
	return props, p
}

// TestSpecRequestBodies checks the request fields plugin-api.yaml documents are
// all fields the controllers read.
func TestSpecRequestBodies(t *testing.T) {
	covers(t, "REQ_003")
	var doc map[string]any
	_, opsByID := loadSpec(t)
	raw := readSpecMap(t)
	doc = raw
	paths := doc["paths"].(map[string]any)
	for id, op := range opsByID {
		item := paths[op.Path].(map[string]any)
		o := item[strings.ToLower(op.Method)].(map[string]any)
		rb, ok := o["requestBody"].(map[string]any)
		if !ok {
			continue
		}
		schema := rb["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)
		props, propSchemas := schemaProps(doc, schema)
		key := id
		if s, _ := schema["type"].(string); s == "array" {
			key += "[]"
		}
		allowed, ok := backendBodyKeys[key]
		if !ok {
			if len(props) > 0 {
				t.Errorf("%s documents body fields %v but has no backend key list", id, props)
			}
			continue
		}
		if bad := subset(props, allowed); len(bad) > 0 {
			t.Errorf("%s documents body fields the controller does not read: %v", id, bad)
		}
		if id == "createPayment" {
			pk, _ := propSchemas["packages"].(map[string]any)
			itemProps, _ := schemaProps(doc, pk)
			if bad := subset(itemProps, backendBodyKeys["createPayment[]"]); len(bad) > 0 {
				t.Errorf("createPayment packages[] documents fields the controller does not read: %v", bad)
			}
		}
	}
}

// errorModel extracts the gen Error model from an SDK error.
func errorModel(err error) (*TebexPlugin.Error, bool) {
	var apiErr *TebexPlugin.GenericOpenAPIError
	if !errors.As(err, &apiErr) {
		return nil, false
	}
	m, ok := apiErr.Model().(TebexPlugin.Error)
	if !ok {
		return nil, false
	}
	return &m, true
}

// TestContractAuthErrors calls every authenticated operation with a wrong
// secret and with none; the fake answers 403 like AuthenticationMiddleware.
func TestContractAuthErrors(t *testing.T) {
	covers(t, "AUTH_002")
	fake := &fakeAPI{}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	for _, secret := range []string{"wrong-secret", ""} {
		client, _, ctx := newSDK(srv.URL, secret)
		for _, op := range sortedOps() {
			if op.Spec.Public() {
				continue
			}
			op := op
			t.Run(op.OperationId+"/secret="+secret, func(t *testing.T) {
				fake.respond(fixtures[op.OperationId][0])
				err := op.Do(ctx, client, funcs.NewVarStore(contractVars()))
				m, ok := errorModel(err)
				if !ok {
					t.Fatalf("403 was not returned as an Error model: %v", err)
				}
				if m.ErrorCode != 403 || m.ErrorMessage == "" {
					t.Errorf("Error = %+v, want error_code 403 and a message", m)
				}
			})
		}
	}
}

// readSpecMap parses plugin-api.yaml into generic maps.
func readSpecMap(t *testing.T) map[string]any {
	t.Helper()
	b := mustRead(t, specPath())
	var doc map[string]any
	if err := yamlUnmarshal(b, &doc); err != nil {
		t.Fatalf("parse spec: %v", err)
	}
	return doc
}

// TestContractErrors returns each documented 400/404/422 Error response and
// checks the gen SDK exposes it as the Error model.
func TestContractErrors(t *testing.T) {
	covers(t, "ERR_001")
	_, ops := loadSpec(t)
	reg := funcs.BuildRegistry()
	checked := 0
	for id, op := range ops {
		for code, r := range op.Responses {
			if code != "400" && code != "404" && code != "422" {
				continue
			}
			if !contentRefs(r.Content, "#/components/schemas/Error") {
				continue // e.g. getPayment's 404 sends []
			}
			status, _ := strconv.Atoi(code)
			regOp := reg[id]
			msg := "The required resource could not be found"
			t.Run(id+"/"+code, func(t *testing.T) {
				fake, client, _, ctx := startFake(t)
				fake.respond(errorBody(status, msg))
				err := regOp.Do(ctx, client, funcs.NewVarStore(contractVars()))
				m, ok := errorModel(err)
				if !ok {
					t.Fatalf("%d was not returned as an Error model: %v", status, err)
				}
				if int(m.ErrorCode) != status || m.ErrorMessage != msg {
					t.Errorf("Error = %+v, want {%d %q}", m, status, msg)
				}
			})
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no documented Error responses found")
	}
}
