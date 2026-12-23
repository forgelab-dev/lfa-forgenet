# syntax=docker/dockerfile:1
#
# Image du serveur ForgeNet : le binaire, le dashboard compilé (ADR-0009), la
# CLI docker avec Compose, que le serveur appelle pour les stacks (ADR-0003), et
# restic, que lance le conteneur jetable des sauvegardes (ADR-0020).
# Construite depuis la racine du dépôt :
#   docker build -f deploy/Dockerfile -t forgenet-server .
#
# Chaque image de base est épinglée par version et par empreinte.
#
# Image publiée pour amd64 et arm64 (docs/RELEASING.md) : le dashboard et le
# binaire Go sont compilés sur la plateforme de build ($BUILDPLATFORM), pour
# la cible, sans émulation ; seule l'image finale est propre à l'architecture.

FROM --platform=$BUILDPLATFORM node:26.4.0-alpine@sha256:725aeba2364a9b16beae49e180d83bd597dbd0b15c47f1f28875c290bfd255b9 AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.26.12-alpine@sha256:d8fb4fff81351d1107e8cf6e1e542e556dcb78bb55e70631c65813e4a4e685dd AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY pkg/ pkg/
# Le catalogue du Marketplace, embarqué dans le binaire (ADR-0018).
COPY templates/ templates/
ARG VERSION=0.1.0-alpha.dev
ARG GIT_COMMIT=unknown
# Date du commit compilé (RFC3339, UTC), fournie par la CI : la même source
# donne la même date, contrairement à l'heure de la construction.
ARG BUILD_DATE=unknown
ARG TARGETOS
ARG TARGETARCH
# Réglages de plus, pour le seul test de mise à jour avec un vrai Docker
# (deploy/tests/maj_vrai_docker.sh) : il y vise un registre et un faux GitHub
# locaux. Vide pour toute image publiée.
ARG EXTRA_LDFLAGS=""
# SQLite en Go pur (modernc) : binaire statique, sans cgo, donc compilable
# pour une autre architecture.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
    -ldflags "-s -w -X github.com/forgelab-dev/lfa-forgenet/internal/version.Version=${VERSION} -X github.com/forgelab-dev/lfa-forgenet/internal/version.GitCommit=${GIT_COMMIT} -X github.com/forgelab-dev/lfa-forgenet/internal/version.BuildDate=${BUILD_DATE} ${EXTRA_LDFLAGS}" \
    -o /out/forgenet-server ./cmd/forgenet-server

# restic 0.20.0 (BSD-2-Clause), copié de l'image officielle : son empreinte
# couvre toutes les architectures, et Docker prend le binaire de la cible.
# internal/backup/integration_test.go essaie ce même binaire.
FROM restic/restic:0.20.0@sha256:93999df80d4ac6cb148e82d2ef1fe6a81996f17ff535e772723538211b31555a AS restic

FROM docker:29.9.3-cli@sha256:5a7af0dcb0e46c803efe9b45371dd21cb500e5b4453250394ac6f06d49b6e6f1

# Un utilisateur sans droits : l'accès à Docker passe par le groupe du socket,
# ajouté au lancement (group_add), jamais par root.
RUN addgroup -S -g 10001 forgenet \
    && adduser -S -D -H -u 10001 -G forgenet -h /var/lib/forgenet forgenet \
    && mkdir -p /var/lib/forgenet \
    && chown forgenet:forgenet /var/lib/forgenet \
    && chmod 0700 /var/lib/forgenet

COPY --from=server /out/forgenet-server /usr/local/bin/forgenet-server
COPY --from=web /src/web/dist /usr/share/forgenet/web
COPY --from=restic /usr/bin/restic /usr/bin/restic

# HOME et DOCKER_CONFIG pointent vers /tmp : le système de fichiers du
# conteneur est en lecture seule (docker-compose.yml).
ENV FORGENET_ENVIRONMENT=production \
    FORGENET_SERVER_HOST=0.0.0.0 \
    FORGENET_DATABASE_PATH=/var/lib/forgenet/forgenet.db \
    FORGENET_WEB_ROOT=/usr/share/forgenet/web \
    FORGENET_LOG_FORMAT=json \
    HOME=/tmp \
    DOCKER_CONFIG=/tmp/.docker

USER 10001:10001
WORKDIR /var/lib/forgenet
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/forgenet-server"]
