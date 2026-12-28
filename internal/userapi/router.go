package userapi

import (
	_ "embed"
	"net/http"

	"github.com/alexedwards/scs/v2"

	"go-demo/internal/httpx"
)

//go:embed openapi.yaml
var openAPISpec []byte

type Deps struct {
	Products       *ProductService
	Auth           *AuthService
	Sessions       *scs.SessionManager
	DB             httpx.Pinger
	InternalAPIURL string
}

func NewRouter(deps Deps) http.Handler {
	auth := &authHandler{service: deps.Auth, sessions: deps.Sessions}
	products := &productHandler{service: deps.Products}
	site := newSiteHandler(deps.InternalAPIURL)

	unauthorized := httpx.HandlerFunc(func(http.ResponseWriter, *http.Request) error {
		return &httpx.Error{Status: http.StatusUnauthorized, Message: "Unauthorized"}
	})
	api := func(h httpx.HandlerFunc) http.Handler {
		return auth.requireUser(h, unauthorized)
	}
	page := func(h httpx.HandlerFunc) http.Handler {
		return auth.requireUser(h, http.RedirectHandler("/login", http.StatusSeeOther))
	}

	app := http.NewServeMux()
	app.Handle("GET /{$}", page(site.home))
	app.Handle("GET /login", httpx.HandlerFunc(auth.loginPage))
	app.Handle("POST /login", httpx.HandlerFunc(auth.login))
	app.Handle("POST /logout", httpx.HandlerFunc(auth.logout))
	app.Handle("GET /product/view", api(products.view))
	app.Handle("POST /product/create", api(products.create))
	app.Handle("POST /product/save", api(products.save))
	app.Handle("POST /product/send-for-review", api(products.sendForReview))

	csrf := http.NewCrossOriginProtection()
	csrf.SetDenyHandler(httpx.HandlerFunc(func(http.ResponseWriter, *http.Request) error {
		return &httpx.Error{Status: http.StatusForbidden, Message: "Cross-origin request is denied"}
	}))

	root := http.NewServeMux()
	httpx.RegisterHealth(root, deps.DB)
	httpx.RegisterSwagger(root, "User API", openAPISpec)
	root.Handle("/", httpx.Chain(app, csrf.Handler, deps.Sessions.LoadAndSave))

	return httpx.LogRequests(root)
}
