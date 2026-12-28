FROM golang:1.26-bookworm AS build

WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download && go mod verify

COPY . .

RUN go test -mod=readonly ./... && \
    CGO_ENABLED=0 go build -mod=readonly -o /out/api ./cmd/api

FROM alpine:3.22

RUN adduser -D -H app

COPY --from=build /out/api /api

USER app

EXPOSE 8080

ENTRYPOINT ["/api"]
