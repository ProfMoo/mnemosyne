package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"go.uber.org/fx"

	"github.com/profmoo/mnemosyne/gen/api"
	"github.com/profmoo/mnemosyne/internal/config"
)

// NewServer returns the HTTP server for the Mnemosyne UI and API.
func NewServer(params NewServerParams) *http.Server {
	strictHandler := api.NewStrictHandlerWithOptions(
		params.Handler,
		params.MiddlewareStack,
		api.StrictHTTPServerOptions{
			ResponseErrorHandlerFunc: writeInternalError,
		},
	)

	mux := http.NewServeMux()
	apiHandler := api.HandlerFromMux(strictHandler, mux)
	// Listen for API requests on the API prefix.
	prefixedAPI := http.StripPrefix(strings.TrimSuffix(params.Config.APIPrefix, "/"), api.Handler(strictHandler))
	mux.Handle(params.Config.APIPrefix, prefixedAPI)
	// Serve static files on the root path.
	static := os.DirFS(params.Config.FrontendDir)
	mux.Handle("/", http.FileServer(http.FS(static)))

	apiServer := &http.Server{
		Addr:              params.Config.BindAddress,
		Handler:           apiHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return apiServer
}

func writeInternalError(w http.ResponseWriter, request *http.Request, _ error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	response := api.ErrorResponse{
		Code: "INTERNAL_ERROR", Message: "An internal error occurred",
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		slog.ErrorContext(request.Context(), "write error response", "error", err)
	}
}

type NewServerParams struct {
	fx.In

	Handler *handler

	Config *config.Config

	MiddlewareStack []api.StrictMiddlewareFunc
}

func ConstructMiddlewareStack(params ConstructMiddlewareStackParams) []api.StrictMiddlewareFunc {
	middlewares := []api.StrictMiddlewareFunc{}

	middlewares = append(middlewares, params.LoggingMiddleware)

	return middlewares
}

type ConstructMiddlewareStackParams struct {
	fx.In

	LoggingMiddleware api.StrictMiddlewareFunc
}
