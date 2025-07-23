FROM golang:latest AS build
WORKDIR /build
COPY go.mod go.sum .
RUN go mod download
COPY . .
RUN go build .

FROM alpine:latest AS app
WORKDIR /app
RUN apk add --no-cache libc6-compat
COPY --from=build /build/fedilogue /app/fedilogue
ENTRYPOINT ["/app/fedilogue"]
