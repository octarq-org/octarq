FROM node:22-alpine AS web
RUN corepack enable && corepack prepare pnpm@11.8.0 --activate
WORKDIR /src
COPY packages/plugin-sdk/ ./packages/plugin-sdk/
RUN cd packages/plugin-sdk && pnpm install && pnpm build
WORKDIR /src/examples/agent-ops/web
COPY examples/agent-ops/web/package.json examples/agent-ops/web/pnpm-workspace.yaml examples/agent-ops/web/pnpm-lock.yaml ./
COPY examples/agent-ops/web/ ./
RUN pnpm install --frozen-lockfile
RUN pnpm build

FROM golang:1.27.5 AS builder
WORKDIR /src
COPY server/go.mod server/go.sum ./server/
COPY server/ ./server/
COPY examples/agent-ops/go.mod examples/agent-ops/go.sum ./examples/agent-ops/
COPY examples/agent-ops/ ./examples/agent-ops/
COPY --from=web /src/examples/agent-ops/web/dist ./examples/agent-ops/web/dist
RUN cd examples/agent-ops && CGO_ENABLED=0 go build -o /out/agent-ops ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/agent-ops /app/agent-ops
EXPOSE 8080
ENTRYPOINT ["/app/agent-ops"]
CMD ["server"]
