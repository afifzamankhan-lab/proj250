# SUST CSE Portal - Next.js frontend er image (Usama, Day 8)
# stage 1 package install ar build kore; stage 2 te shudhu `next start` er ja lage.
FROM node:22-alpine AS builder
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build -- --webpack

FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production
# root na, normal user hisabe chalai
RUN addgroup -S app && adduser -S app -G app
COPY --from=builder /app/package.json /app/package-lock.json ./
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/.next ./.next
COPY --from=builder /app/public ./public
USER app
EXPOSE 3000
CMD ["npx", "next", "start", "-p", "3000"]
