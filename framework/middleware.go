package framework

type Middleware func(HandlerFunc) HandlerFunc
