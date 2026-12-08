FROM alpine:3.23
ARG TARGETARCH
RUN apk upgrade --no-cache \
    && apk add --no-cache tzdata \
    && addgroup -g 1000 banking \
    && adduser -u 1000 -G banking -D -h /home/banking -s /bin/bash banking

ENV TZ=America/Sao_Paulo \
    ARCH="-amd64"

WORKDIR /application
COPY application /application/application
RUN chown banking:banking /application


USER banking

EXPOSE 8080
ENTRYPOINT ["./application"]
