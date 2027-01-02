FROM node:22-alpine AS web
RUN corepack enable && corepack prepare pnpm@11.8.0 --activate
WORKDIR /src
COPY packages/plugin-sdk/ ./packages/plugin-sdk/
RUN cd packages/plugin-sdk && pnpm install && pnpm build
WORKDIR /src/examples/b2b-saas/web
COPY examples/b2b-saas/web/package.json examples/b2b-saas/web/pnpm-workspace.yaml examples/b2b-saas/web/pnpm-lock.yaml ./
COPY examples/b2b-saas/web/ ./
RUN pnpm install --frozen-lockfile
RUN pnpm build

FROM golang:1.27.5 AS builder
WORKDIR /src
COPY server/go.mod server/go.sum ./server/
COPY server/ ./server/
COPY examples/b2b-saas/go.mod examples/b2b-saas/go.sum ./examples/b2b-saas/
COPY examples/b2b-saas/ ./examples/b2b-saas/
COPY --from=web /src/examples/b2b-saas/web/dist ./examples/b2b-saas/web/dist
RUN cd examples/b2b-saas && CGO_ENABLED=0 go build -o /out/b2b-saas ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/b2b-saas /app/b2b-saas
EXPOSE 8080
ENTRYPOINT ["/app/b2b-saas"]
CMD ["server"]
