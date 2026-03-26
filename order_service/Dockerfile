FROM golang:1.17-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/order_srv ./main.go

FROM alpine:3.19
WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY --from=build /out/order_srv /app/order_srv
COPY conf /app/conf
CMD ["/app/order_srv","-conf","/app/conf/config.yaml"]
