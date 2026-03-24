package http

import (
	"net/http"

	"go.uber.org/zap"

	"choice/internal/http/handler"
)

// withCORS оборачивает хендлер заголовками CORS и обрабатывает preflight-запросы.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func newRouter(productStore handler.ProductStore, commentStore handler.CommentStore, photoStore handler.PhotoStore, logger *zap.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("front")))

	mux.HandleFunc("/health", handler.Health)

	ph := handler.NewProductHandler(productStore, logger)
	mux.HandleFunc("POST /products", ph.Create)
	mux.HandleFunc("GET /products", ph.List)
	mux.HandleFunc("GET /products/{id}", ph.GetByID)
	mux.HandleFunc("PUT /products/{id}", ph.Update)
	mux.HandleFunc("DELETE /products/{id}", ph.Delete)

	ch := handler.NewCommentHandler(commentStore, logger)
	mux.HandleFunc("POST /comments", ch.Create)
	mux.HandleFunc("GET /comments", ch.List)
	mux.HandleFunc("GET /comments/{id}", ch.GetByID)
	mux.HandleFunc("PUT /comments/{id}", ch.Update)
	mux.HandleFunc("DELETE /comments/{id}", ch.Delete)
	mux.HandleFunc("GET /products/{id}/comments", ch.ListByProduct)

	pho := handler.NewPhotoHandler(photoStore, logger)
	mux.HandleFunc("POST /photos", pho.Create)
	mux.HandleFunc("GET /photos", pho.List)
	mux.HandleFunc("GET /photos/{id}", pho.GetByID)
	mux.HandleFunc("PUT /photos/{id}", pho.Update)
	mux.HandleFunc("DELETE /photos/{id}", pho.Delete)
	mux.HandleFunc("GET /products/{id}/photos", pho.ListByProduct)

	return withCORS(mux)
}
