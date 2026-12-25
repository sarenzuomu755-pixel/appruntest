FROM golang:1.25 AS builder
WORKDIR /src
COPY go.mod *.go ./
ENV CGO_ENABLED=0
RUN go test ./... && go build -trimpath -o /app .

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /app /app
EXPOSE 8080
CMD ["/app"]
