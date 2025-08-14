# Usar la imagen oficial de Go
FROM golang:1.21.7

# Establecer el directorio de trabajo dentro del contenedor
WORKDIR /app

# Copiar los archivos go.mod y go.sum
COPY go.mod go.sum ./

# Descargar todas las dependencias
RUN go mod download
RUN go mod tidy

# Copiar el código fuente del proyecto
COPY . .

# Compilar la aplicación
RUN go build -o cmd/vinylapi ./cmd/

# Exponer el puerto en el que se ejecutará la aplicación
EXPOSE 3001

# Ejecutar la aplicación
#CMD ["./cmd/vinylapi"]
ENTRYPOINT [ "./cmd/vinylapi" ]
