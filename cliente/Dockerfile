FROM golang:1.24

WORKDIR /app
COPY . .

RUN go mod init cliente && go mod tidy && go build -o cliente

CMD ["./cliente"]
