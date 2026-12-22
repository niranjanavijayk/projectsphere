FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -o /out/api ./cmd/api && CGO_ENABLED=0 go build -o /out/seed ./cmd/seed

FROM alpine:3.22
RUN adduser -D app && mkdir -p /app/uploads && chown app /app/uploads
WORKDIR /app
COPY --from=build /out/ ./
USER app
EXPOSE 8080
CMD ["./api"]
