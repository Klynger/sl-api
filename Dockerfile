# Compiles the programs. Only what the next stage copies ends up in the image.
FROM golang:1.26-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Without cgo each program is a single file that needs nothing else to run.
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/api ./cmd/migrate ./cmd/seed

FROM alpine:3.24

WORKDIR /sl-api
COPY --from=build /out/ ./bin/
COPY migrations ./migrations

# "nobody", as a number so Kubernetes can tell it is not root.
USER 65534:65534

CMD ["/sl-api/bin/api"]
EXPOSE 8080
