# web/ui
FROM docker.io/library/node:24-trixie-slim AS web

RUN npm install --global pnpm@12.9.1

WORKDIR /src/web

COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile --ignore-scripts

COPY web/ ./
RUN pnpm exec nuxt generate

# go
FROM docker.io/library/golang:1.27.0-trixie AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ cmd/
COPY config/ config/
COPY database/ database/
COPY internal/ internal/
COPY pkg/ pkg/

RUN rm -rf internal/adapter/ui/dist && mkdir -p internal/adapter/ui/dist
COPY --from=web /src/web/.output/public internal/adapter/ui/dist/

RUN CGO_ENABLED=1 go build -trimpath -ldflags "-s -w" -o /out/proipam ./cmd/api

RUN mkdir -p /out/data

# build
# Base image sets USER to 65532:65532 (nonroot user)
FROM gcr.io/distroless/base-debian13:nonroot

LABEL maintainer="Luan Mateus <221057600042@estudante.ifb.edu.br>"
LABEL org.opencontainers.image.authors="Luan Mateus" \
      org.opencontainers.image.vendor="Luan Mateus" \
      org.opencontainers.image.title="prototypeIPAM" \
      org.opencontainers.image.description="proIPAM is a functional prototype of an IPAM for small networks, with support for IPv4 only" \
      org.opencontainers.image.source="https://github.com/luanmateuz/proipam" \
      org.opencontainers.image.url="https://github.com/luanmateuz/proipam"

COPY --from=build /out/proipam /usr/local/bin/proipam
COPY --from=build --chown=65532:65532 /out/data /data

WORKDIR /data
VOLUME /data

ENV PROIPAM_DATABASE_PATH=/data/ipam.db

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/proipam"]
