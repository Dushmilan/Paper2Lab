FROM node:22-slim AS deps
# Pin to the repo's packageManager (root package.json) — newer pnpm majors
# changed how approved build scripts are configured.
RUN corepack enable && corepack prepare pnpm@9.0.0 --activate
WORKDIR /app
COPY package.json ./
RUN pnpm install --no-frozen-lockfile

FROM node:22-slim AS build
RUN corepack enable && corepack prepare pnpm@9.0.0 --activate
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY . .
RUN pnpm build

FROM node:22-slim
WORKDIR /app
ENV NODE_ENV=production
COPY --from=build /app/.next ./.next
COPY --from=build /app/node_modules ./node_modules
COPY package.json next.config.ts ./
EXPOSE 3000
CMD ["sh", "-c", "npx next start -p 3000"]
