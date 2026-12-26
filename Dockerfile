FROM debian:12-slim AS web
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl git unzip xz-utils \
 && git clone --depth 1 --branch 3.50.4 https://github.com/flutter/flutter /flutter
ENV PATH=/flutter/bin:$PATH
RUN flutter precache --web
WORKDIR /app
COPY app/pubspec.yaml app/pubspec.lock ./
RUN flutter pub get --enforce-lockfile
COPY app .
RUN flutter build web --release --no-web-resources-cdn

FROM golang:1.27 AS server
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend .
RUN CGO_ENABLED=0 go build -o /recallroute .

# This image has no shell and no root user.
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=server /recallroute .
COPY backend/models models
COPY --from=web /app/build/web web
ENV WEB_DIR=web ADDR=:8080
CMD ["./recallroute"]
