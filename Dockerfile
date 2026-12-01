FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /auction ./cmd/auction

FROM alpine:3.20
WORKDIR /app
COPY --from=build /auction /app/auction
COPY web ./web
COPY cmd/auction/.env ./cmd/auction/.env
EXPOSE 8081
CMD ["/app/auction"]
