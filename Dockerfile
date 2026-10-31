# Build stage: compile a static binary.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /server ./cmd/server

# Run stage: only the binary, no Go toolchain.
FROM alpine:3.22
COPY --from=build /server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
