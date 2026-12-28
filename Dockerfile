# Build the application from source
FROM golang:1.26 AS build-stage

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /discord-reply-bot ./cmd

# Run the tests in the container
FROM build-stage AS run-test-stage
RUN go test -v -race ./...

# Deploy the application binary into a lean image
FROM gcr.io/distroless/static-debian12:nonroot AS build-release-stage

WORKDIR /

COPY --from=build-stage /discord-reply-bot /discord-reply-bot

USER nonroot:nonroot

ENTRYPOINT ["/discord-reply-bot"]