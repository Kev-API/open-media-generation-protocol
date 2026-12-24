FROM golang:1.26.10-alpine AS build
WORKDIR /src
COPY core core
COPY runtime runtime
COPY providers providers
COPY gateway gateway
WORKDIR /src/gateway
RUN CGO_ENABLED=0 GOWORK=off go build -mod=readonly -trimpath -o /omgp .
FROM alpine:3.23
RUN apk add --no-cache ca-certificates && mkdir /media-store && chown 65532:65532 /media-store
COPY --from=build /omgp /usr/local/bin/omgp
COPY gateway/LICENSE gateway/THIRD-PARTY-NOTICES.txt /licenses/
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/omgp"]
