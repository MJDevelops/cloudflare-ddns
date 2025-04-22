FROM golang:1.24.2-alpine AS build
WORKDIR /app
COPY . .
RUN go mod download
#RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /app/cloudflare-ddns .
RUN go build -o /app/cloudflare-ddns .

FROM alpine:latest
RUN mkdir -p /app
WORKDIR /app
COPY --from=build /app/cloudflare-ddns .
ENTRYPOINT ["./cloudflare-ddns"]