# Etapa de build con imagen más pequeña
FROM golang:1.24.4-alpine AS builder

# Solo instalar UPX para compresión máxima
RUN apk add --no-cache upx

WORKDIR /app

# Copiar dependencias primero para cache
COPY go.mod ./
RUN go mod download && go mod tidy

# Copiar código fuente
COPY *.go ./

# Compilar con máxima optimización
RUN CGO_ENABLED=0 GOOS=linux go build \
  -ldflags="-w -s -buildid=" \
  -trimpath \
  -tags netgo \
  -installsuffix netgo \
  -o game-life .

# Comprimir binario al máximo
RUN upx --ultra-brute --lzma /app/game-life

# Imagen final ultraminima
FROM scratch

# Copiar solo el binario comprimido
COPY --from=builder /app/game-life /game-life

# Ejecutar directamente
ENTRYPOINT ["/game-life"]
