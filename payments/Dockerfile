FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/payments .

FROM alpine:3.21
COPY --from=build /out/payments /payments
EXPOSE 8080
ENTRYPOINT ["/payments"]
