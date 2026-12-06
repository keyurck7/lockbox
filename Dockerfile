FROM golang:1.23-bookworm AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -mod=mod -trimpath -o /lockbox ./cmd/api
FROM debian:bookworm-slim
COPY --from=build /lockbox /usr/local/bin/lockbox
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/lockbox"]
