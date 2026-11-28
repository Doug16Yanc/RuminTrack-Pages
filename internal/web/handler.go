package web

import (
	"html/template"
	"io/fs"
	"log"
	"net/http"
)

func New() (http.Handler, error) {
	funcs := template.FuncMap{"inc": func(i int) int { return i + 1 }}

	// Um conjunto por página, para cada uma poder definir seu próprio "content".
	parse := func(page string) *template.Template {
		return template.Must(template.New("").Funcs(funcs).ParseFS(assets,
			"templates/layouts/*.html",
			"templates/partials/*.html",
			"templates/pages/"+page,
		))
	}
	index, notFound := parse("index.html"), parse("404.html")

	static, err := fs.Sub(assets, "static")
	if err != nil {
		return nil, err
	}

	render := func(w http.ResponseWriter, status int, t *template.Template, data any) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(status)
		if err := t.ExecuteTemplate(w, "base", data); err != nil {
			log.Println("erro ao renderizar:", err)
		}
	}

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/",
		cache(http.FileServerFS(static))))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		render(w, http.StatusOK, index, Conteudo)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		render(w, http.StatusNotFound, notFound, Conteudo)
	})
	return secure(mux), nil
}

func cache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		next.ServeHTTP(w, r)
	})
}

func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}
