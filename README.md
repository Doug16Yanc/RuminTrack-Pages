# RuminTrack Pages

Página de apresentação do **RuminTrack**, sistema de rastreabilidade e manejo de bovinos, caprinos e ovinos para o pequeno e o médio produtor.

O RuminTrack nasceu como projeto de iniciação científica no **IFCE Campus Boa Viagem**, junto ao **GETESA** (Grupo de Pesquisa em Tecnologias Aplicadas ao Desenvolvimento do Semiárido). Este repositório contém apenas o site de apresentação, não o sistema em si, que está em fase de homologação.

## Como funciona

O site é escrito em Go com `html/template`. O conteúdo fica em structs Go, os templates e os arquivos estáticos são embutidos no binário com `go:embed`, e há dois modos de uso:

- **Servidor:** `cmd/server` sobe um servidor HTTP, útil no desenvolvimento local.
- **Site estático:** `cmd/build` executa os mesmos templates e grava o HTML pronto em `dist/`, que é o que vai para a hospedagem (Render, como Static Site).

## Estrutura

```
.
├── cmd/
│   ├── server/main.go      # servidor HTTP (desenvolvimento local)
│   └── build/main.go       # gerador do site estático (dist/)
├── internal/web/
│   ├── content.go          # todo o conteúdo da página (textos, números, listas)
│   ├── handler.go          # rotas, render dos templates e middlewares
│   ├── embed.go            # go:embed de templates/ e static/
│   ├── templates/
│   │   ├── layouts/        # base.html
│   │   ├── partials/       # header.html, footer.html
│   │   └── pages/          # index.html, 404.html
│   └── static/
│       ├── css/            # style.css
│       ├── icons/          # ícones de recursos e de tecnologias
│       ├── images/         # imagens do site
│       └── js/             # menu.js (menu mobile)
├── dist/                   # saída do build (commitada, é o que o Render publica)
├── Dockerfile              # opcional, para rodar o servidor em contêiner
└── go.mod
```

## Requisitos

- Go, na versão indicada no `go.mod`.
- Opcional: Docker, se quiser rodar o servidor em contêiner.

## Desenvolvimento local

Para ver o site com o servidor Go:

```
go run ./cmd/server
```

Abra `http://localhost:8080`. A porta pode ser trocada pela variável de ambiente `PORT`. Existe também a rota `/healthz`, que responde `ok`.

Como templates e arquivos estáticos são embutidos no binário, reinicie o servidor depois de editar HTML, CSS ou conteúdo.

## Editando o conteúdo

Os textos, os números da faixa de destaques, os recursos, os passos, as tecnologias e os domínios do modelo de dados ficam em `internal/web/content.go`. Altere lá e gere o site de novo.

Antes de publicar, preencha o campo `Email` em `content.go`: é ele que alimenta o botão "Entrar em contato".

## Gerando o site estático

```
go run ./cmd/build
```

O comando recria a pasta `dist/` com:

- `index.html` e `404.html`, renderizados pelo mesmo handler do servidor;
- `static/`, cópia de `internal/web/static`.

Para testar o resultado, sirva a pasta por HTTP (não abra o arquivo direto no navegador, porque os caminhos começam em `/static/`):

```
python3 -m http.server 8000 -d dist
```

## Publicação (Render)

1. Gere o `dist/` e **commite** a pasta. Ela não deve estar no `.gitignore`.
2. No Render, crie um **Static Site** conectado a este repositório.
3. Configure **Publish Directory** como `dist`. O Build Command pode ficar vazio.
4. A cada atualização: edite, rode `go run ./cmd/build`, commite o `dist/` e faça push.

Observação: no site estático, o middleware de cabeçalhos de segurança e o cache de `cmd/server` não são aplicados. Configure esses cabeçalhos na hospedagem, se necessário.

## Docker (opcional)

Para rodar o servidor em contêiner:

```
docker build -t rumintrack-pages .
docker run --rm -p 8080:8080 rumintrack-pages
```

## Licença

A definir.