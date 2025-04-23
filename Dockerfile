FROM golang:1.24.2-alpine AS build
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o /app/cloudflare-ddns .

FROM alpine:latest
RUN mkdir -p /app/config
WORKDIR /app
COPY --from=build /app/cloudflare-ddns .
ENTRYPOINT ["./cloudflare-ddns"]