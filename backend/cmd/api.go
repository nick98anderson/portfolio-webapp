package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
	"github.com/jackc/pgx/v5"
	repo "github.com/nick98anderson/portfolio-webapp/backend/internal/db/sqlc"
	"github.com/nick98anderson/portfolio-webapp/backend/internal/media"
	"github.com/nick98anderson/portfolio-webapp/backend/internal/projects"
)

func (app *application) mount() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(middleware.RequestID)

	// Rate limit per IP. Comes after RealIP so it limits the visitor's real
	// address, not the proxy's. Over the limit returns 429 Too Many Requests.
	r.Use(httprate.LimitByIP(100, time.Minute))

	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("All good"))
	})

	queries := repo.New(app.db)

	mediaService := media.NewService(queries)
	mediaHandler := media.NewHandler(mediaService)

	r.Get("/media", mediaHandler.ListMedia)
	r.Get("/media/{id}", mediaHandler.GetMedia)
	r.Post("/media", mediaHandler.CreateMedia)

	projectService := projects.NewService(queries)
	projectHandler := projects.NewHandler(projectService)
	r.Get("/projects", projectHandler.ListProjects)
	r.Get("/projects/{id}", projectHandler.GetProject)
	// Writes get a stricter limit on top of the global one.
	r.With(httprate.LimitByIP(10, time.Minute)).Post("/projects", projectHandler.CreateProject)

	return r

}

// run
func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Minute,
	}
	log.Printf("server has started %s", app.config.addr)
	return srv.ListenAndServe()
}

type application struct {
	config config
	db     *pgx.Conn
}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}
