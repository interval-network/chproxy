FROM alpine:3.25

RUN apk upgrade --no-cache && \
    apk add --no-cache ca-certificates curl

COPY chproxy /

EXPOSE 9090

ENTRYPOINT ["/chproxy"]
CMD [ "--help" ]
