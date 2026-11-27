FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod tidy && go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /fridgechef-api ./main.go

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /fridgechef-api .
EXPOSE 8080
CMD ["./fridgechef-api"]