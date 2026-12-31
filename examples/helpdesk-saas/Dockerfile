FROM node:22-alpine AS web
RUN corepack enable && corepack prepare pnpm@11.8.0 --activate
WORKDIR /src/web
COPY web/package.json web/pnpm-workspace.yaml ./
COPY web/ ./
RUN if [ -f pnpm-lock.yaml ]; then pnpm install --frozen-lockfile; else pnpm install; fi
RUN pnpm build

FROM golang:1.27.5 AS builder
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -o /out/helpdesk-saas ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/helpdesk-saas /app/helpdesk-saas
EXPOSE 8080
ENTRYPOINT ["/app/helpdesk-saas"]
CMD ["server"]
