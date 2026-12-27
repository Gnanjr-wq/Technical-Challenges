FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY . .
RUN go mod tidy && go test ./... && CGO_ENABLED=0 go build -o /out/api ./cmd/api
FROM alpine:3.22
RUN adduser -D -H app
USER app
COPY --from=build /out/api /api
EXPOSE 8080
ENTRYPOINT ["/api"]
