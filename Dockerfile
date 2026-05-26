FROM golang:1.26.3 AS build

WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/trends-service ./cmd/trends-service

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/trends-service /trends-service
COPY migrations /migrations

USER nonroot:nonroot
EXPOSE 8080

ENTRYPOINT ["/trends-service"]
