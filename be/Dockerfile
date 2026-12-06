FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# alpine rather than distroless: busybox wget gives compose a healthcheck.
FROM alpine:3.22
WORKDIR /app
COPY --from=build /out/api /usr/local/bin/api
ENV ADDR=:8080 DB_PATH=/app/data/app.db
EXPOSE 8080
VOLUME /app/data
HEALTHCHECK --interval=5s --timeout=3s --retries=10 \
  CMD wget -qO- http://localhost:8080/health || exit 1
ENTRYPOINT ["api"]
CMD ["serve"]
