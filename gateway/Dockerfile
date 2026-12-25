FROM golang:1.26.10-alpine@sha256:87c65a688975c0b1d4585d204874c45ca78354670e3a5f11368c5a492303d696 AS build
WORKDIR /src
COPY core core
COPY runtime runtime
COPY providers providers
COPY gateway gateway
WORKDIR /src/gateway
RUN CGO_ENABLED=0 GOWORK=off go build -mod=readonly -trimpath -o /omgp .
FROM alpine:3.23@sha256:469c9ea410b9215eaee7976ba6c0639039b444be8e5d638f7abbada189971eb2
RUN apk add --no-cache ca-certificates && mkdir /media-store && chown 65532:65532 /media-store
COPY --from=build /omgp /usr/local/bin/omgp
COPY gateway/LICENSE gateway/THIRD-PARTY-NOTICES.txt /licenses/
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/omgp"]
