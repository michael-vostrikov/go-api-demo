package userapi

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2/memstore"

	"go-demo/internal/domain"
)

func newTestServer(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()

	products := newFakeProducts(domain.Product{ID: 1, UserID: 1, Name: "Name"}, domain.Product{ID: 2, UserID: 2})
	server := httptest.NewServer(NewRouter(Deps{
		Products: NewProductService(fakeTx{}, products, &fakeReviews{reviews: map[int]domain.Review{}}),
		Auth:     NewAuthService(fakeUsers{}),
		Sessions: NewSessionManager(memstore.NewWithCleanupInterval(0), time.Minute, false),
		DB:       fakePinger{},
	}))
	t.Cleanup(server.Close)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := server.Client()
	client.Jar = jar

	return server, client
}

func login(t *testing.T, server *httptest.Server, client *http.Client, password string) int {
	t.Helper()

	resp, err := client.PostForm(server.URL+"/login", url.Values{"username": {"user"}, "password": {password}})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	return resp.StatusCode
}

func send(t *testing.T, client *http.Client, method, url, body string, headers ...string) (int, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	return resp.StatusCode, string(data)
}

func TestAuthentication(t *testing.T) {
	server, client := newTestServer(t)
	view := server.URL + "/product/view?id=1"

	if status, _ := send(t, client, http.MethodGet, view, ""); status != http.StatusUnauthorized {
		t.Errorf("anonymous: got %d", status)
	}
	if status := login(t, server, client, "wrong"); status != http.StatusUnauthorized {
		t.Errorf("wrong password: got %d", status)
	}
	if status := login(t, server, client, "123"); status != http.StatusOK {
		t.Errorf("login: got %d", status)
	}
	if status, _ := send(t, client, http.MethodGet, view, ""); status != http.StatusOK {
		t.Errorf("authenticated: got %d", status)
	}
	if status, _ := send(t, client, http.MethodPost, server.URL+"/logout", ""); status != http.StatusOK {
		t.Errorf("logout: got %d", status)
	}
	if status, _ := send(t, client, http.MethodGet, view, ""); status != http.StatusUnauthorized {
		t.Errorf("after logout: got %d", status)
	}
}

func TestCrossOriginRequestIsDenied(t *testing.T) {
	server, client := newTestServer(t)
	login(t, server, client, "123")

	status, _ := send(t, client, http.MethodPost, server.URL+"/product/create", `{"name":"Name"}`,
		"Origin", "https://example.com")
	if status != http.StatusForbidden {
		t.Errorf("got %d", status)
	}
}

func TestInputValidation(t *testing.T) {
	server, client := newTestServer(t)
	login(t, server, client, "123")

	tests := map[string]struct {
		path, body string
		status     int
		response   string
	}{
		"empty name":      {"/product/create", `{"name":""}`, 400, `{"name":["Must be set"]}`},
		"max name":        {"/product/create", `{"name":"` + strings.Repeat("я", 100) + `"}`, 200, ""},
		"long name":       {"/product/create", `{"name":"` + strings.Repeat("я", 101) + `"}`, 400, `{"name":["Length must be at most 100"]}`},
		"wrong type":      {"/product/create", `{"name":1}`, 400, `{"name":["Invalid type: number"]}`},
		"empty body":      {"/product/create", ``, 400, `{"status":400,"message":"Request body is empty"}`},
		"invalid JSON":    {"/product/create", `{"name"`, 400, `{"status":400,"message":"Request body is not valid JSON"}`},
		"two objects":     {"/product/create", `{"name":"a"}{}`, 400, `{"status":400,"message":"Request body must contain a single JSON object"}`},
		"large body":      {"/product/create", `{"name":"` + strings.Repeat("a", 2<<20) + `"}`, 413, `{"status":413,"message":"Request body is too large"}`},
		"missing fields":  {"/product/save?id=1", `{}`, 400, `{"description":["Must be set"],"name":["Must be set"]}`},
		"zero category":   {"/product/save?id=1", `{"categoryId":0,"name":"a","description":""}`, 400, `{"categoryId":["Must be at least 1"]}`},
		"unknown one":     {"/product/save?id=1", `{"categoryId":9,"name":"a","description":""}`, 400, `{"categoryId":["Category does not exist"]}`},
		"valid save":      {"/product/save?id=1", `{"name":"a","description":""}`, 200, ""},
		"missing id":      {"/product/save", `{}`, 400, `{"id":["Must be set"]}`},
		"invalid id":      {"/product/save?id=99999999999", `{}`, 400, `{"id":["Must be a positive integer"]}`},
		"another user":    {"/product/send-for-review?id=2", ``, 403, `{"status":403,"message":"Access denied"}`},
		"unknown product": {"/product/send-for-review?id=99", ``, 404, `{"status":404,"message":"Not Found"}`},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			status, response := send(t, client, http.MethodPost, server.URL+tt.path, tt.body)
			if status != tt.status {
				t.Errorf("got status %d, want %d: %s", status, tt.status, response)
			}
			if tt.response != "" && response != tt.response {
				t.Errorf("got %s, want %s", response, tt.response)
			}
		})
	}
}
