FROM golang:1.24.2

WORKDIR /app

ENV GOPROXY=https://goproxy.cn,direct
ENV LANG=C.UTF-8
ENV LC_ALL=C.UTF-8

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main .

EXPOSE 8080

CMD ["./main"]
