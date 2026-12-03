FROM golang:1.27-alpine AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /out/core-service ./cmd/core-service

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/core-service /core-service
EXPOSE 8443
ENTRYPOINT ["/core-service"]
