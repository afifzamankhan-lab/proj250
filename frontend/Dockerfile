# SUST CSE Portal - Next.js frontend image (Usama - Day 8)
# Stage 1 installs packages and builds; stage 2 only keeps what `next start` needs.
FROM node:22-alpine AS builder
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build -- --webpack

FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production
# Run as a normal user, not root
RUN addgroup -S app && adduser -S app -G app
COPY --from=builder /app/package.json /app/package-lock.json ./
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/.next ./.next
COPY --from=builder /app/public ./public
USER app
EXPOSE 3000
CMD ["npx", "next", "start", "-p", "3000"]
