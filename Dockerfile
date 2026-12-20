# Build stage
FROM golang:1.22-alpine AS build

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/go-http-server .

# Runtime stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates

COPY --from=build /out/go-http-server /usr/local/bin/go-http-server

ENV PORT=8080
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/go-http-server"]
