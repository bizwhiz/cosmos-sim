# Build stage
FROM golang:1.21-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o cosmos-sim ./cmd/server

# Run stage
FROM alpine:latest
WORKDIR /app
COPY --from=build /app/cosmos-sim .
EXPOSE 8080
CMD ["./cosmos-sim"]
