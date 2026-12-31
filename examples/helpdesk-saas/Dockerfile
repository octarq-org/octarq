FROM node:22-alpine AS web
RUN corepack enable && corepack prepare pnpm@11.8.0 --activate
WORKDIR /src/examples/helpdesk-saas/web
COPY examples/helpdesk-saas/web/package.json examples/helpdesk-saas/web/pnpm-workspace.yaml ./
COPY examples/helpdesk-saas/web/ ./
RUN if [ -f pnpm-lock.yaml ]; then pnpm install --frozen-lockfile; else pnpm install; fi
RUN pnpm build

FROM golang:1.27.5 AS builder
WORKDIR /src
COPY server/go.mod server/go.sum ./server/
COPY server/ ./server/
COPY examples/helpdesk-saas/go.mod examples/helpdesk-saas/go.sum ./examples/helpdesk-saas/
COPY examples/helpdesk-saas/ ./examples/helpdesk-saas/
COPY --from=web /src/examples/helpdesk-saas/web/dist ./examples/helpdesk-saas/web/dist
RUN cd examples/helpdesk-saas && CGO_ENABLED=0 go build -o /out/helpdesk-saas ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/helpdesk-saas /app/helpdesk-saas
EXPOSE 8080
ENTRYPOINT ["/app/helpdesk-saas"]
CMD ["server"]
