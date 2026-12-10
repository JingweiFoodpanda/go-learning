package main

import (
	"net/http"
	"time"

	"github.com/justinas/alice"
)

func (app *application) Serve() error {
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      app.routes(),
		ErrorLog:     app.errorLog,
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	return srv.ListenAndServe()
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	defaultMiddleware := alice.New(app.recover, app.logger)
	secureMiddleware := alice.New(app.session.Enable, app.authenticate)
	authMiddleware := secureMiddleware.Append(app.requireAuth)

	mux.Handle("GET /{$}", secureMiddleware.ThenFunc(app.home))
	mux.Handle("GET /about", secureMiddleware.ThenFunc(app.about))
	mux.Handle("GET /login", secureMiddleware.ThenFunc(app.login))
	mux.Handle("POST /login", secureMiddleware.ThenFunc(app.loginPost))
	mux.Handle("GET /logout", secureMiddleware.ThenFunc(app.logout))
	mux.Handle("GET /register", secureMiddleware.ThenFunc(app.register))
	mux.Handle("POST /register", secureMiddleware.ThenFunc(app.registerPost))
	mux.Handle("GET /submit", authMiddleware.ThenFunc(app.submit))
	mux.Handle("POST /submit", authMiddleware.ThenFunc(app.submitPost))
	mux.Handle("POST /posts/{id}/vote", authMiddleware.ThenFunc(app.vote))
	mux.Handle("GET /posts/{id}", secureMiddleware.ThenFunc(app.postShow))
	mux.Handle("POST /posts/{id}/comments", authMiddleware.ThenFunc(app.postComment))
	return defaultMiddleware.Then(mux)
}
