// Salve como cmd/build/main.go e rode da raiz do projeto: go run ./cmd/build
package main

import (
	"io/fs"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	"rumintrack-pages/internal/web" // mesmo module name do seu go.mod
)

const (
	saida     = "dist"
	pastaStat = "internal/web/static" // pasta do go:embed, relativa à raiz do projeto
)

func main() {
	h, err := web.New()
	if err != nil {
		log.Fatal(err)
	}

	if err := os.RemoveAll(saida); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(saida, 0o755); err != nil {
		log.Fatal(err)
	}

	// Cada página é pedida ao próprio handler, então o HTML é idêntico ao do servidor.
	paginas := []struct {
		caminho string
		arquivo string
		status  int
	}{
		{"/", "index.html", http.StatusOK},
		{"/__nao-existe__", "404.html", http.StatusNotFound},
	}
	for _, p := range paginas {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p.caminho, nil))
		if rec.Code != p.status {
			log.Fatalf("%s: esperava status %d, veio %d", p.caminho, p.status, rec.Code)
		}
		if err := os.WriteFile(filepath.Join(saida, p.arquivo), rec.Body.Bytes(), 0o644); err != nil {
			log.Fatal(err)
		}
		log.Println("gerado:", p.arquivo)
	}

	if err := copiarPasta(pastaStat, filepath.Join(saida, "static")); err != nil {
		log.Fatal(err)
	}
	log.Println("static copiado; site pronto em ./" + saida)
}

func copiarPasta(origem, destino string) error {
	return filepath.WalkDir(origem, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(origem, p)
		if err != nil {
			return err
		}
		alvo := filepath.Join(destino, rel)
		if d.IsDir() {
			return os.MkdirAll(alvo, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(alvo, b, 0o644)
	})
}
