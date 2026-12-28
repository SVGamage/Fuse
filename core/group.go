package core

// Group registers routes that share a path prefix and middleware. Create one with
// App.Group or Group.Group.
type Group struct {
	app        *App
	prefix     string
	middleware []Middleware
}

// Group returns a Group whose routes start with prefix and run mw after the global
// middleware. Group middleware runs only when one of the group's routes matches,
// and can read path parameters.
func (a *App) Group(prefix string, mw ...Middleware) *Group {
	a.init()
	return &Group{
		app:        a,
		prefix:     normalizePath(prefix, a.strictSlash),
		middleware: appendMiddleware(nil, mw...),
	}
}

// Group returns a nested Group. Its prefix and middleware are added to those of g.
func (g *Group) Group(prefix string, mw ...Middleware) *Group {
	if g == nil || g.app == nil {
		return nil
	}

	return &Group{
		app:        g.app,
		prefix:     joinPaths(g.prefix, prefix, g.app.strictSlash),
		middleware: appendMiddleware(g.middleware, mw...),
	}
}

// Get registers h for GET and HEAD requests to path within the group.
func (g *Group) Get(path string, h HandlerFunc) {
	g.On("GET", path, h)
}

// Post registers h for POST requests to path within the group.
func (g *Group) Post(path string, h HandlerFunc) {
	g.On("POST", path, h)
}

// Put registers h for PUT requests to path within the group.
func (g *Group) Put(path string, h HandlerFunc) {
	g.On("PUT", path, h)
}

// Patch registers h for PATCH requests to path within the group.
func (g *Group) Patch(path string, h HandlerFunc) {
	g.On("PATCH", path, h)
}

// Delete registers h for DELETE requests to path within the group.
func (g *Group) Delete(path string, h HandlerFunc) {
	g.On("DELETE", path, h)
}

// All registers h for every standard HTTP method on path within the group.
func (g *Group) All(path string, h HandlerFunc) {
	if g == nil || g.app == nil {
		return
	}

	for _, method := range allMethods {
		g.On(method, path, h)
	}
}

// On registers h for method requests to path within the group. See App.On for path
// syntax.
func (g *Group) On(method string, path string, h HandlerFunc) {
	if g == nil || g.app == nil {
		return
	}

	fullPath := joinPaths(g.prefix, path, g.app.strictSlash)
	g.app.on(method, fullPath, h, g.middleware...)
}
