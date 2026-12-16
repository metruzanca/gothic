# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS build

RUN apk add --no-cache ca-certificates
WORKDIR /src

COPY site/go.mod site/go.sum ./
RUN go mod download

COPY site/ ./
RUN go generate ./...
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-w -s" -o /out/gothic.run .

FROM alpine:3.22

RUN adduser -D -u 10001 app
WORKDIR /app

COPY --from=build /out/gothic.run ./gothic.run
COPY README.md ./content/README.md
COPY docs ./content/docs

ENV PORT=8080
ENV DOCS_DIR=/app/content

USER app
EXPOSE 8080

CMD ["./gothic.run"]
