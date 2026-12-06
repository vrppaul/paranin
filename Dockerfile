# syntax=docker/dockerfile:1.29.0@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# The one image the site and the keep both run (docs/ARCHITECTURE.md, ADR-0006, Deployment): `paranin serve` and
# `paranin keep`. It builds the page, draws the cards and the CV, builds a static binary and checks the release they
# make, then keeps only what a server reads, on distroless's static image as its nonroot user: no shell, no package
# manager. Every base is pinned by digest beside its tag; a bump moves both. The build reads the commit (.dockerignore),
# and writes the same files from the same commit: -trimpath, no build id, and every time stamp inside from
# SOURCE_DATE_EPOCH.

# The time every stamp inside the image takes, the PDF's among them: the commit's where the builder passes it; Coolify,
# which builds the deployed image from main, passes none, so it stays fixed at the epoch.
ARG SOURCE_DATE_EPOCH=0

# The page's build: Vite, at the tools web/pnpm-lock.yaml pins, by the pnpm web/package.json names, which corepack
# fetches and checks. The page reads the design's fonts beside it.
FROM node:24.23.0-trixie-slim@sha256:83079001d4ca6bf276035aa1c7b819b9542fc87a858a4fdc52ccc014bbf92143 AS page
WORKDIR /source/web
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN corepack enable && pnpm install --frozen-lockfile
COPY design/fonts /source/design/fonts
COPY web/ ./
RUN pnpm build

# The binary, static and stripped of its paths and build id, at the toolchain go.mod pins; and Typst at the version
# internal/typst pins, its download held to its sha256, which draws the cards and the CV. Typst's archive is xz, which
# tar unpacks by Debian's xz-utils, a tool of this stage alone.
FROM golang:1.27.4-trixie@sha256:0265811751813d84b20ece57dc7af6c2f9832595c5e8dc3d138f05aca9f9bf28 AS binary
ARG SOURCE_DATE_EPOCH
ENV CGO_ENABLED=0 GOFLAGS="-trimpath -buildvcs=false" PATH="/opt/typst:${PATH}"
# xz-utils at the version Debian's archive carries: it keeps no older one, so a pinned version fails the next build
# after a point release; the tool unpacks an archive whose sha256 is checked first, and no file of it reaches the image
# hadolint ignore=DL3008
RUN apt-get update && apt-get install --yes --no-install-recommends xz-utils && rm -rf /var/lib/apt/lists/*
WORKDIR /source
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
COPY scripts/typst scripts/typst
RUN go build -ldflags="-s -w -buildid=" -o /out/paranin ./cmd/paranin \
    && mkdir /opt/typst && go run ./scripts/typst /opt/typst
COPY design design
COPY content content
COPY --from=page /source/build/web build/web
# The content a reader may read, every draft left out (paranin publish), so a public image holds no post its author
# has not let out; then the cards and the CV of it, and the release they make with the page checked as the site loads
# it, so an image that would not start is never built
RUN /out/paranin publish content published \
    && SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH}" /out/paranin draw published build/drawn \
    && /out/paranin check published build/web build/drawn
# The folders the two containers mount their volumes at, made here as no shell runs in the last stage; Docker gives a
# new named volume the owner and mode of the folder it is mounted at
RUN mkdir -p /out/folders/keep /out/folders/letters /out/folders/ssh

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
# The keep's user and the site's, and the group both are in, which the keep gives its socket to (deploy/compose.yaml)
ARG KEEP_USER=10001
ARG SITE_USER=10002
ARG SOCKET_GROUP=10100
COPY --from=binary /out/paranin /usr/local/bin/paranin
COPY --from=binary /source/published /srv/paranin/content
COPY --from=binary /source/build/web /srv/paranin/build/web
COPY --from=binary /source/build/drawn /srv/paranin/build/drawn
# The socket's folder: the keep's, which the site's group enters and no one else does, so the socket is never open to
# another user, whatever its mode while the keep makes it
COPY --from=binary --chown=${KEEP_USER}:${SOCKET_GROUP} --chmod=0750 /out/folders/keep /run/paranin/keep
# The letters' folder and the host key's, each its own user's alone
COPY --from=binary --chown=${KEEP_USER}:${KEEP_USER} --chmod=0700 /out/folders/letters /var/lib/paranin/letters
COPY --from=binary --chown=${SITE_USER}:${SITE_USER} --chmod=0500 /out/folders/ssh /etc/paranin/ssh
WORKDIR /srv/paranin
ENTRYPOINT ["/usr/local/bin/paranin"]
CMD ["serve", "/srv/paranin/content", "/srv/paranin/build/web", "/srv/paranin/build/drawn"]
