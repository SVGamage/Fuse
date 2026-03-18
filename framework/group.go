package framework

type Group struct {
	app        *App
	prefix     string
	middleware []Middleware
}

func (a *App) Group(prefix string, mw ...Middleware) *Group {
	a.init()
	return &Group{
		app:        a,
		prefix:     normalizePath(prefix, a.strictSlash),
		middleware: appendMiddleware(nil, mw...),
	}
}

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

func (g *Group) Get(path string, h HandlerFunc) {
	g.On("GET", path, h)
}

func (g *Group) Post(path string, h HandlerFunc) {
	g.On("POST", path, h)
}

func (g *Group) Put(path string, h HandlerFunc) {
	g.On("PUT", path, h)
}

func (g *Group) Patch(path string, h HandlerFunc) {
	g.On("PATCH", path, h)
}

func (g *Group) Delete(path string, h HandlerFunc) {
	g.On("DELETE", path, h)
}

func (g *Group) All(path string, h HandlerFunc) {
	if g == nil || g.app == nil {
		return
	}

	for _, method := range allMethods {
		g.On(method, path, h)
	}
}

func (g *Group) On(method string, path string, h HandlerFunc) {
	if g == nil || g.app == nil {
		return
	}

	fullPath := joinPaths(g.prefix, path, g.app.strictSlash)
	g.app.on(method, fullPath, h, g.middleware...)
}
