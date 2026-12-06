FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /lockbox ./cmd/api
FROM debian:bookworm-slim
COPY --from=build /lockbox /usr/local/bin/lockbox
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/lockbox"]
