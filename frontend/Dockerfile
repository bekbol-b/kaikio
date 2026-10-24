FROM node:24-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY api.inc /etc/nginx/conf.d/api.inc
COPY landing/ /usr/share/nginx/landing/
COPY --from=web /web/dist/ /usr/share/nginx/web/
