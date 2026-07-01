FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./

COPY . .

RUN go build -o server .

# ---- Run ----
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/banners ./banners

EXPOSE 8080

LABEL maintainer="mnyapola <onyapolamayan@gmail.com>"
LABEL description="ASCII-ART-WEB - Go server that converts text to ASCII banners"
LABEL version="1.0"

CMD ["./server"]


