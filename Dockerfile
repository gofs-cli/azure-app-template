FROM golang:1.27.5 AS build

WORKDIR /go/src/app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -tags cloud -trimpath -o /go/bin/app ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /go/bin/app /
EXPOSE 8080
CMD ["/app"]
