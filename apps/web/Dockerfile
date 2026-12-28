FROM node:22-alpine AS deps
WORKDIR /workspace/apps/web
COPY apps/web/package.json apps/web/package-lock.json ./
RUN npm ci

FROM deps AS dev
COPY apps/web/ ./
COPY scripts/ /workspace/scripts/
COPY contracts/scripts/ /workspace/contracts/scripts/
COPY contracts/generator/ /workspace/contracts/generator/
COPY contracts/samples/ /workspace/contracts/samples/
COPY contracts/json-schema/blueprint.json /workspace/contracts/json-schema/

# Runs the browser tests. The version must match "@playwright/test" in package.json.
FROM mcr.microsoft.com/playwright:v1.66.1-noble AS browser
WORKDIR /workspace/apps/web
COPY apps/web/package.json apps/web/package-lock.json ./
RUN npm ci
COPY apps/web/ ./

FROM deps AS build
COPY apps/web/ ./
ENV NEXT_TELEMETRY_DISABLED=1
RUN npm run build

FROM node:22-alpine AS runtime
WORKDIR /app
ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1
RUN addgroup --system --gid 1001 nodejs && adduser --system --uid 1001 nextjs
COPY --from=build --chown=nextjs:nodejs /workspace/apps/web/public ./public
COPY --from=build --chown=nextjs:nodejs /workspace/apps/web/.next/standalone ./
COPY --from=build --chown=nextjs:nodejs /workspace/apps/web/.next/static ./.next/static
USER nextjs
EXPOSE 3000
ENV PORT=3000
ENV HOSTNAME="0.0.0.0"
CMD ["node", "server.js"]
