package middleware

import "net/http"

type Middleware func(http.Handler) http.Handler

type Manager struct {
	globalMiddlewares []Middleware
	middlewares       *Middlewares
}

func NewManager(middlewares *Middlewares) *Manager {
	return &Manager{
		globalMiddlewares: make([]Middleware, 0),
		middlewares:       middlewares,
	}
}

func (mngr *Manager) Use(middlewares ...Middleware) {
	mngr.globalMiddlewares = append(mngr.globalMiddlewares, middlewares...)
}

func (mngr *Manager) WithAuth(next http.Handler) http.Handler {
	return mngr.middlewares.AuthenticateJWT(next)
}

func (mngr *Manager) WrapMux(handler http.Handler) http.Handler {
	h := handler

	// apply global middlewares in reverse order so they wrap properly
	for i := len(mngr.globalMiddlewares) - 1; i >= 0; i-- {
		h = mngr.globalMiddlewares[i](h)
	}

	return h
}