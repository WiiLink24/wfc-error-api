FROM golang:alpine AS builder

# We assume only git is needed for all dependencies.
# openssl is already built-in.
RUN apk add -U --no-cache git

RUN adduser -D server
USER server
WORKDIR /home/server

# Cache pulled dependencies if not updated.
COPY go.mod .
COPY go.sum .
RUN go mod download

# Copy necessary parts of the source into builder's source
COPY *.go ./
COPY error_codes.json .

# Build to name "app".
RUN go build -o app .

FROM alpine:latest

RUN adduser -D server
USER server
WORKDIR /home/server

COPY --from=builder /home/server/app .

EXPOSE 8999
CMD ["./app"]
