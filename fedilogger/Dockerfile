FROM golang:latest AS build
WORKDIR /build
COPY go.mod go.sum .
RUN go mod download
COPY . .
RUN go build .

FROM alpine:latest
WORKDIR /app
COPY --from=build /build/fedilogger /app/fedilogger
ENTRYPOINT ["/app/restapi"]
