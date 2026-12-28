package userapi

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"net/http"
)

//go:embed templates/*.html
var templateFS embed.FS

var templates = template.Must(template.ParseFS(templateFS, "templates/*.html"))

type endpoint struct {
	Method   string
	URL      string
	Query    string
	Body     string
	External bool
}

type homePage struct {
	Username  string
	Endpoints []endpoint
}

type siteHandler struct {
	endpoints []endpoint
}

func newSiteHandler(internalAPIURL string) *siteHandler {
	return &siteHandler{endpoints: []endpoint{
		{Method: http.MethodGet, URL: "/product/view", Query: "id=1"},
		{Method: http.MethodPost, URL: "/product/create", Body: "{\n  \"name\": \"Product 4\"\n}"},
		{
			Method: http.MethodPost,
			URL:    "/product/save",
			Query:  "id=1",
			Body:   "{\n  \"categoryId\": 2,\n  \"name\": \"Product 1\",\n  \"description\": \"Description of product 1\"\n}",
		},
		{Method: http.MethodPost, URL: "/product/send-for-review", Query: "id=1"},
		{Method: http.MethodPost, URL: internalAPIURL + "/review/accept", Query: "id=1", External: true},
		{Method: http.MethodPost, URL: internalAPIURL + "/review/decline", Query: "id=1", External: true},
	}}
}

func (h *siteHandler) home(w http.ResponseWriter, r *http.Request) error {
	return renderPage(w, http.StatusOK, "home.html", homePage{
		Username:  currentUser(r.Context()).Username,
		Endpoints: h.endpoints,
	})
}

func renderPage(w http.ResponseWriter, status int, name string, data any) error {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, name, data); err != nil {
		return fmt.Errorf("render %s: %w", name, err)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
	return nil
}
