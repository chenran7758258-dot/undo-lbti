FROM golang:1.24.2 AS build

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/lbti ./cmd/undo

FROM gcr.io/distroless/base-debian12

WORKDIR /app

COPY --from=build /out/lbti /app/lbti

ENV PORT=8080

EXPOSE 8080

ENTRYPOINT ["/app/lbti"]
