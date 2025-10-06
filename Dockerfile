ARG GO_VERSION=1.24.0

FROM golang:${GO_VERSION}-alpine AS builder


RUN go env -w GOPROXY=direct
RUN apk add --no-cache git
RUN apk --no-cache add ca-certificates && update-ca-certificates

WORKDIR /src


COPY ./go.mod ./go.sum ./
RUN go mod download

COPY ./ ./

RUN CGO_ENABLE=0 go build \
    -installsuffix 'static' \
    -o /rest-websocket .

FROM scratch AS runner

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etcs/ssl/certs

COPY --from=builder /src/.env ./

COPY --from=builder /rest-websocket /rest-websocket

EXPOSE 5050

ENTRYPOINT [ "/rest-websocket" ]



