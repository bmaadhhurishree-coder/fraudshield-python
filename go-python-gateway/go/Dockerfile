FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -trimpath -o /gateway .
FROM alpine:3.22
RUN adduser -D -u 10001 app
COPY --from=build /gateway /gateway
USER app
EXPOSE 8080
ENTRYPOINT ["/gateway"]
