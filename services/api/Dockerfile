FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go test ./... && go build -o /out/nexusgrc-api ./cmd/api

FROM alpine:3.21
RUN adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=build /out/nexusgrc-api /app/nexusgrc-api
USER appuser
EXPOSE 8080
CMD ["/app/nexusgrc-api"]

