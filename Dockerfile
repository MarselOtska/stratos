FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 go build -o /gateway ./cmd/gateway
FROM alpine:3.23
WORKDIR /app
COPY --from=build /gateway .
COPY migrations migrations
USER 65532
ENV ADDR=:8787
HEALTHCHECK CMD wget -qO- http://127.0.0.1:8787/health/ready || exit 1
ENTRYPOINT ["./gateway"]
