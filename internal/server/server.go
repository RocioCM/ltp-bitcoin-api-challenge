package server

import (
	"log"
	"net/http"
	"time"

	"go-project/internal/server/routes"
	"go-project/pkg/constants"

	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
)

type Server struct {
	server *http.Server
}

// Initialize the server and mount the endpoints
func New(port string) (*Server, error) {
	r := chi.NewRouter()

	// Basic CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:     []string{"https://*", "http://*"},
		AllowedMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:     []string{"Accept", "Authorization", "Content-Type"},
		AllowOriginFunc:    func(r *http.Request, origin string) bool { return true },
		AllowCredentials:   true,
		OptionsPassthrough: true,
		Debug:              false,
		MaxAge:             300,
	}))

	r.Mount(constants.BASE_PATH, routes.New())

	serv := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadTimeout:       100 * time.Second,
		WriteTimeout:      100 * time.Second,
		TLSConfig:         nil,
		ReadHeaderTimeout: 100 * time.Second,
		IdleTimeout:       100 * time.Second,
		MaxHeaderBytes:    1000,
		TLSNextProto:      nil,
		ConnState:         nil,
		ErrorLog:          nil,
		BaseContext:       nil,
		ConnContext:       nil,
	}

	server := Server{server: serv}
	return &server, nil
}

func (serv *Server) Start() {
	log.Printf("Server listening on port %s", constants.PORT)
	log.Fatal(serv.server.ListenAndServe())
}
