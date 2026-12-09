# Two stages: the first has the full Go toolchain and compiles the program; the
# second contains only the compiled binary. The final image is about 40 MB instead
# of several hundred, so it deploys and starts faster.

# ---- Build stage ----
FROM golang:1.27-alpine AS build
WORKDIR /src

# Copy the dependency list before the source code. Docker caches each step and
# reuses it while its inputs are unchanged, so dependencies are downloaded again
# only when go.mod or go.sum change, not on every code change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 produces a fully self-contained binary that needs no C libraries,
# so it runs on the minimal image below.
RUN CGO_ENABLED=0 go build -o /backend .

# ---- Run stage ----
FROM alpine:3.22
# apk is Alpine's package installer. CA certificates are the list of trusted
# certificate authorities, used to check that the database server is genuine.
# They are only consulted when DATABASE_URL uses sslmode=verify-full; with
# sslmode=require the connection is encrypted but the certificate is not checked.
RUN apk add --no-cache ca-certificates
COPY --from=build /backend /backend

# Run as an unprivileged user: if the program were ever compromised, the
# attacker would not have root inside the container.
USER nobody

# Documentation only: the server listens on $PORT (8080 by default; Render sets its own).
EXPOSE 8080
ENTRYPOINT ["/backend"]
