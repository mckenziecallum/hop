FROM golang:1.22-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=1 go build -ldflags "-s -w -X github.com/mckenziecallum/hop/cmd.Version=${VERSION}" -o /hop .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=builder /hop /usr/local/bin/hop

EXPOSE 8111
VOLUME ["/data"]
ENTRYPOINT ["hop", "serve", "--db", "/data/data.db"]
