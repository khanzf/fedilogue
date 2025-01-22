FROM golang:alpine
WORKDIR /app
COPY fedilogger fedilogger
RUN ls -la ./
RUN pwd
ENV DATABASE_URL "postgres://$PGUSER:$PGPASSWORD@db/$PGDATABASE"
CMD ["/app/fedilogger"]
