FROM golang:1.27-alpine AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /out/core-service ./cmd/core-service
RUN CGO_ENABLED=0 go build -o /out/audit-service ./cmd/audit-service
RUN CGO_ENABLED=0 go build -o /out/reindex ./cmd/reindex

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/core-service /core-service
COPY --from=build /out/audit-service /audit-service
COPY --from=build /out/reindex /reindex
EXPOSE 8443 8444
ENTRYPOINT ["/core-service"]
