FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /plugin .

FROM gcr.io/distroless/static-debian12:nonroot

USER 65532
COPY --from=builder /plugin /plugin
ENTRYPOINT ["/plugin"]
