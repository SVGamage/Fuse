package core

import (
	"io"
	"net/http"
	"net/http/httptest"
)

// Test runs req through the app without a network connection and returns the
// recorded response.
func (a *App) Test(req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	a.ServeHTTP(rec, req)
	return rec
}

// TestPath is like Test, but builds the request from a method, path and body. Body
// may be nil.
func (a *App) TestPath(method, path string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	return a.Test(req)
}
