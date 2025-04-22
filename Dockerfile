FROM golang:latest AS build
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o /app/cloudflare-ddns ./

FROM scratch
COPY --from=build /app/cloudflare-ddns ./cloudflare-ddns
CMD ["cloudflare-ddns"]
