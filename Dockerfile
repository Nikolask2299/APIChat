FROM golang:1.25-alpine3.23

WORKDIR /var/www/golang

ENV GOPROXY=https://goproxy.cn,direct 

COPY . .

RUN go install github.com/githubnemo/CompileDaemon@latest
RUN go install github.com/pressly/goose/v3/cmd/goose@latest

ENTRYPOINT sh -c 'goose -dir ./Service/migrations up && CompileDaemon --build="go build -o chat-server ./Service/chats/cmd/main.go" --command=./chat-server '

