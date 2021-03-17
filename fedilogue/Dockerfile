FROM golang:alpine
COPY . /app
WORKDIR /app
RUN apk add postgresql-client
RUN go build .
ENV DATABASE_URL "postgres://fedilogue:fedilogue@db/fedilogue"
ENV PGPASSWORD "fedilogue"
ENTRYPOINT ["./entrypoint.sh"]
