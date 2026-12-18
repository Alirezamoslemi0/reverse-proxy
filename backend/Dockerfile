FROM golang:1.26-alpine AS build
WORKDIR /app
COPY go.mod main.go ./
RUN go build -o app main.go

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/app .
CMD ["./app"]
