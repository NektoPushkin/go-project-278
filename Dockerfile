# Build backend
FROM golang:1.27-alpine AS backend-builder
RUN apk add --no-cache git
WORKDIR /build/code

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
go mod download

# Версия goose берётся из go.mod, где он объявлен директивой tool, а не из
# `@latest`: иначе образ соберётся с другой версией, чем у вас локально.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go install tool \
    && echo "--- go env ---" \
    && go env GOBIN GOPATH GOTOOLCHAIN \
    && echo "--- tool directive in build context ---" \
    && grep -n "^tool" go.mod \
    && echo "--- /go/bin ---" \
    && ls -la /go/bin/
        
COPY . .

RUN --mount=type=cache,target=/root/.cache/go-build \
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /build/app .

# 3) Runtime
FROM alpine:3.22

WORKDIR /app

COPY --from=backend-builder /build/app /app/bin/app

COPY --from=backend-builder build/code/db/migrations /app/db/migrations
COPY --from=backend-builder /build/goose /usr/local/bin/goose

COPY bin/run.sh /app/bin/run.sh
RUN chmod +x /app/bin/run.sh

EXPOSE 8080

CMD ["/app/bin/run.sh"]