# --- Etapa 1: Build ---
# --- CORRECCIÓN: Cambiado de 1.21-alpine a 1.25-alpine ---
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copiar dependencias y descargarlas
COPY go.mod go.sum ./
RUN go mod download

# Copiar el resto del código fuente
COPY . .

# Compilar la aplicación
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o profile-service .

# --- Etapa 2: Run ---
FROM alpine:latest

WORKDIR /root/

# Copiar el ejecutable compilado de la etapa anterior
COPY --from=builder /app/profile-service .

# Exponer el puerto
EXPOSE 8081

# Comando de ejecución
CMD ["./profile-service"]