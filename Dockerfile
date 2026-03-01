FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o poker-api

FROM gcr.io/distroless/base-debian12
WORKDIR /
COPY --from=builder /app/poker-api /poker-api
EXPOSE 8080
ENTRYPOINT ["/poker-api"]