package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestContrastStylesheetBeforeLogin(t *testing.T) {
	t.Setenv("PASSWORD", "test-password")
	engine := gin.New()
	SetupTemplates(engine, false)
	AppendRouters(engine, nil, false)

	const stylesheet = "/static/css/contrast.css"
	login := httptest.NewRecorder()
	engine.ServeHTTP(login, httptest.NewRequest(http.MethodGet, authUrl, nil))
	if login.Code != http.StatusOK || !strings.Contains(login.Body.String(), `href="`+stylesheet+"?") {
		t.Fatal("login page is missing the contrast stylesheet")
	}

	css := httptest.NewRecorder()
	engine.ServeHTTP(css, httptest.NewRequest(http.MethodGet, stylesheet, nil))
	if css.Code != http.StatusOK || !strings.HasPrefix(css.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("stylesheet response: %d %q", css.Code, css.Header().Get("Content-Type"))
	}
}
