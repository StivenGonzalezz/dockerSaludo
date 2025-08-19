FROM golang:1.24

# Carpeta de trabajo
WORKDIR /app

# copio el .sum y .mod
COPY go.mod go.sum ./
RUN go mod download

# copio el resto de codigo
COPY . .

# compilo en binario
RUN go build -o main .

# expongo el puerto
EXPOSE 8080

# comando que se ejecuta el iniciar el contenedor
CMD ["./main"]
