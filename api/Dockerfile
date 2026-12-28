# ---------- etapa 1: compilar ----------
FROM golang:1.27 AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api .

# ---------- etapa 2: imagem final pequena, só com o programa ----------
FROM alpine:3.20
COPY --from=build /api /api
EXPOSE 8080
CMD ["/api"]