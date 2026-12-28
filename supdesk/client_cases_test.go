package supdesk

import (
	"context"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// testdata/client-cases.json holds the calls every SupDesk client library must
// make the same way. It is recorded in the main SupDesk repository
// (packages/mock-server); do not edit it here.
type clientCases struct {
	Calls    []callCase          `json:"calls"`
	Values   map[string][]string `json:"values"`
	Webhooks []webhookCase       `json:"webhooks"`
}

type callCase struct {
	Name      string                     `json:"name"`
	Operation string                     `json:"operation"`
	IDs       []string                   `json:"ids"`
	Params    map[string]json.RawMessage `json:"params"`
	Options   struct {
		IdempotencyKey string `json:"idempotency_key"`
		IfMatch        string `json:"if_match"`
	} `json:"options"`
	Request struct {
		Method  string            `json:"method"`
		Path    string            `json:"path"`
		Query   map[string]string `json:"query"`
		Headers map[string]string `json:"headers"`
		Body    any               `json:"body"`
	} `json:"request"`
	Responses []struct {
		Status  int               `json:"status"`
		Headers map[string]string `json:"headers"`
		Body    json.RawMessage   `json:"body"`
	} `json:"responses"`
	Error *struct {
		Status  int           `json:"status"`
		Code    ErrorCode     `json:"code"`
		Message string        `json:"message"`
		Details []ErrorDetail `json:"details"`
	} `json:"error"`
}

type webhookCase struct {
	Name      string            `json:"name"`
	Version   int               `json:"version"`
	Secret    string            `json:"secret"`
	Payload   string            `json:"payload"`
	Headers   map[string]string `json:"headers"`
	Tolerance int64             `json:"tolerance"`
	Valid     bool              `json:"valid"`
}

func loadClientCases(t *testing.T) clientCases {
	t.Helper()
	raw, err := os.ReadFile("testdata/client-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases clientCases
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

// goName turns "article_categories" into "ArticleCategories".
func goName(name string) string {
	var b strings.Builder
	for _, word := range strings.Split(name, "_") {
		b.WriteString(strings.ToUpper(word[:1]) + word[1:])
	}
	return b.String()
}

// setParams fills a params struct from its JSON form, by `url` or `json` tag,
// and removes what it used from params.
func setParams(t *testing.T, target reflect.Value, params map[string]json.RawMessage) {
	t.Helper()
	for i := 0; i < target.NumField(); i++ {
		field := target.Type().Field(i)
		if field.Anonymous {
			setParams(t, target.Field(i), params)
			continue
		}
		tag := field.Tag.Get("url")
		if tag == "" {
			tag = field.Tag.Get("json")
		}
		name, _, _ := strings.Cut(tag, ",")
		if value, ok := params[name]; ok {
			if err := json.Unmarshal(value, target.Field(i).Addr().Interface()); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			delete(params, name)
		}
	}
}

// callByName calls "beta.testers.get" and the like, and returns the result as
// the JSON the client exposes it as.
func callByName(t *testing.T, client *Client, c callCase) (any, error) {
	t.Helper()
	steps := strings.Split(c.Operation, ".")
	resource := reflect.ValueOf(client)
	for _, step := range steps[:len(steps)-1] {
		resource = reflect.Indirect(resource).FieldByName(goName(step))
	}
	if resource.Kind() != reflect.Pointer {
		resource = resource.Addr()
	}
	method := resource.MethodByName(goName(steps[len(steps)-1]))

	args := []reflect.Value{reflect.ValueOf(context.Background())}
	for _, id := range c.IDs {
		args = append(args, reflect.ValueOf(id))
	}
	if len(args) < method.Type().NumIn()-1 {
		params := reflect.New(method.Type().In(len(args))).Elem()
		setParams(t, params, c.Params)
		args = append(args, params)
	}
	if len(c.Params) > 0 {
		t.Fatalf("no field for %v", c.Params)
	}
	if key := c.Options.IdempotencyKey; key != "" {
		args = append(args, reflect.ValueOf(WithIdempotencyKey(key)))
	}
	if updatedAt := c.Options.IfMatch; updatedAt != "" {
		args = append(args, reflect.ValueOf(WithIfMatch(updatedAt)))
	}

	out := method.Call(args)
	err, _ := out[len(out)-1].Interface().(error)
	if err != nil || len(out) == 1 {
		return nil, err
	}
	result := out[0].Interface()
	if page := reflect.Indirect(out[0]); page.Kind() == reflect.Struct && strings.HasPrefix(page.Type().Name(), "Page[") {
		result = map[string]any{
			"data":       page.FieldByName("Data").Interface(),
			"pagination": page.FieldByName("Pagination").Interface(),
		}
	}
	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	return parseJSON(t, raw), nil
}

func parseJSON(t *testing.T, raw []byte) any {
	t.Helper()
	if len(raw) == 0 {
		return nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("%v in %s", err, raw)
	}
	return value
}

func TestClientCases(t *testing.T) {
	for _, c := range loadClientCases(t).Calls {
		t.Run(c.Name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				checkRequest(t, c, r, parseJSON(t, raw))
				requests++
				if requests > len(c.Responses) {
					w.WriteHeader(http.StatusTeapot)
					return
				}
				response := c.Responses[requests-1]
				for name, value := range response.Headers {
					w.Header().Set(name, value)
				}
				w.WriteHeader(response.Status)
				_, _ = w.Write(response.Body)
			}))
			defer server.Close()
			client, err := New("sd_test_mock", WithBaseURL(server.URL+"/v1"))
			if err != nil {
				t.Fatal(err)
			}

			result, err := callByName(t, client, c)

			if requests != len(c.Responses) {
				t.Errorf("sent %d requests, want %d", requests, len(c.Responses))
			}
			if want := c.Error; want != nil {
				var got *APIError
				if !errors.As(err, &got) {
					t.Fatalf("err = %v, want an APIError", err)
				}
				if got.Status != want.Status || got.Code != want.Code || got.Message != want.Message ||
					len(got.Details) != len(want.Details) ||
					(len(want.Details) > 0 && !reflect.DeepEqual(got.Details, want.Details)) {
					t.Errorf("error = %+v, want %+v", got, want)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := parseJSON(t, c.Responses[len(c.Responses)-1].Body)
			if body, ok := want.(map[string]any); ok && body["pagination"] == nil {
				// Notes have their own kind of paging, and also come back whole.
				if _, isNotes := body["next_cursor"]; !isNotes {
					want = body["data"]
				}
			}
			checkSame(t, "result", result, want)
		})
	}
}

func checkRequest(t *testing.T, c callCase, r *http.Request, body any) {
	t.Helper()
	if r.Method != c.Request.Method || r.URL.Path != c.Request.Path {
		t.Errorf("request = %s %s, want %s %s", r.Method, r.URL.Path, c.Request.Method, c.Request.Path)
	}
	query := map[string]string{}
	for name := range r.URL.Query() {
		query[name] = r.URL.Query().Get(name)
	}
	if !reflect.DeepEqual(query, c.Request.Query) {
		t.Errorf("query = %v, want %v", query, c.Request.Query)
	}
	if !reflect.DeepEqual(body, c.Request.Body) {
		t.Errorf("body = %v, want %v", body, c.Request.Body)
	}
	for _, name := range []string{"idempotency-key", "if-match"} {
		if got := r.Header.Get(name); got != c.Request.Headers[name] {
			t.Errorf("%s = %q, want %q", name, got, c.Request.Headers[name])
		}
	}
}

// checkSame compares decoded JSON. Some fields that can be null are plain
// strings here, so a null may come back as "".
func checkSame(t *testing.T, path string, got, want any) {
	t.Helper()
	switch want := want.(type) {
	case map[string]any:
		object, _ := got.(map[string]any)
		for name := range want {
			// DeviceContext leaves unknown details out when written as JSON.
			if _, ok := object[name]; !ok && !(want[name] == nil && strings.HasSuffix(path, ".device_context")) {
				t.Errorf("%s.%s is missing", path, name)
			}
		}
		for name, value := range object {
			if _, ok := want[name]; !ok {
				t.Errorf("%s.%s = %v, but the API does not send it", path, name, value)
				continue
			}
			checkSame(t, path+"."+name, value, want[name])
		}
	case []any:
		list, _ := got.([]any)
		if len(list) != len(want) {
			t.Errorf("%s has %d items, want %d", path, len(list), len(want))
			return
		}
		for i := range want {
			checkSame(t, path, list[i], want[i])
		}
	case nil:
		if got != nil && got != "" {
			t.Errorf("%s = %v, want null", path, got)
		}
	default:
		if got != want {
			t.Errorf("%s = %v, want %v", path, got, want)
		}
	}
}

func TestClientCasesWebhooks(t *testing.T) {
	for _, c := range loadClientCases(t).Webhooks {
		t.Run(c.Name, func(t *testing.T) {
			header := http.Header{}
			for name, value := range c.Headers {
				header.Set(name, value)
			}
			valid := false
			if c.Version == 2 {
				valid = VerifyWebhookSignatureV2([]byte(c.Payload), header.Get(SignatureV2Header),
					header.Get(TimestampHeader), c.Secret, time.Duration(c.Tolerance)*time.Second)
			} else {
				event, err := ConstructEvent([]byte(c.Payload), header.Get(SignatureHeader), c.Secret)
				if valid = err == nil; valid {
					raw, _ := json.Marshal(event)
					checkSame(t, "event", parseJSON(t, raw), parseJSON(t, []byte(c.Payload)))
				}
			}
			if valid != c.Valid {
				t.Errorf("valid = %v, want %v", valid, c.Valid)
			}
		})
	}
}

// TestClientCasesValues checks that the constants list exactly the values the
// API does. Constants are gone at run time, so it reads them from the source.
func TestClientCasesValues(t *testing.T) {
	prefixes := map[string]string{
		"ChangelogLocale": "Locale", // Go has one type for both kinds of locale.
		"EventType":       "FeedEvent",
	}
	packages, err := parser.ParseDir(token.NewFileSet(), ".", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	constants := map[string]string{}
	for _, file := range packages["supdesk"].Files {
		ast.Inspect(file, func(node ast.Node) bool {
			spec, ok := node.(*ast.ValueSpec)
			if !ok {
				return true
			}
			for i, name := range spec.Names {
				if i < len(spec.Values) {
					if literal, ok := spec.Values[i].(*ast.BasicLit); ok && literal.Kind == token.STRING {
						constants[name.Name], _ = strconv.Unquote(literal.Value)
					}
				}
			}
			return true
		})
	}

	for name, want := range loadClientCases(t).Values {
		if name == "Locale" {
			continue // Part of ChangelogLocale.
		}
		prefix := name
		if other, ok := prefixes[name]; ok {
			prefix = other
		}
		var got []string
		for constant, value := range constants {
			if strings.HasPrefix(constant, prefix) {
				got = append(got, value)
			}
		}
		sort.Strings(got)
		sort.Strings(want)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s constants = %v, want %v", prefix, got, want)
		}
	}
}
