# Usa una imagen de Go más reciente
FROM golang:1.23-alpine 

# Establece el directorio de trabajo dentro del contenedor
WORKDIR /go/src/app

# Copia los archivos de configuración de dependencias
COPY go.mod go.sum ./

# Descarga las dependencias
RUN go mod download

# Copia el código fuente del proyecto
COPY . .

# Expone el puerto que usa Gin
EXPOSE 8080

# Comando para ejecutar la aplicación
CMD ["go", "run", "cmd/api/main.go"]