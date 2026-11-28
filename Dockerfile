# Ajuste a versão do Go para a mesma do seu go.mod
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# O main fica em cmd/server; templates e static já vão dentro do binário (go:embed)
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /server /server
# O servidor lê a porta da variável PORT (padrão 8080)
ENV PORT=8080
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/server"]