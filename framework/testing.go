package framework

import (
	"io"
	"net/http"
	"net/http/httptest"
)

func (a *App) Test(req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	a.ServeHTTP(rec, req)
	return rec
}

func (a *App) TestPath(method, path string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	return a.Test(req)
}
