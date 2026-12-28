package core

// HandlerFunc handles a request. A returned error goes to the app's error handler.
type HandlerFunc func(*Context) error
