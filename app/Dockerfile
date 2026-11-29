# syntax=docker/dockerfile:1

# Стадия сборки выполняется на платформе сборщика, целевая архитектура задаётся компилятору.
FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS build
ARG TARGETOS=linux
ARG TARGETARCH
ARG APP_VERSION=dev
WORKDIR /build
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags "-s -w -X main.version=${APP_VERSION}" -o /out/alerts .

# Стадия выполнения: минимальный образ без компилятора и исходного кода.
FROM alpine:3.21
ARG APP_VERSION=dev
LABEL org.bstu.course="RSIOT" \
      org.bstu.variant="27" \
      org.bstu.slug="230225-v27" \
      org.bstu.student.id="230225" \
      org.opencontainers.image.title="smarthome-alerts" \
      org.opencontainers.image.version="${APP_VERSION}"

COPY --from=build /out/alerts /usr/local/bin/alerts

ENV PORT=8107 \
    STU_ID=230225 \
    STU_VARIANT=27

USER 10001:10001
EXPOSE 8107

# Процесс запускается напрямую (PID 1) и сам обрабатывает SIGTERM.
ENTRYPOINT ["/usr/local/bin/alerts"]
