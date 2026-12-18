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
# Cache-bust the landing CSS/JS on every build: Cloudflare caches .css/.js,
# and a new page with an old stylesheet breaks the layout.
RUN v=$(date +%s) && sed -i "s#/landing\.css\"#/landing.css?v=$v\"#; s#/landing\.js\"#/landing.js?v=$v\"#" \
      /usr/share/nginx/landing/index.html /usr/share/nginx/landing/pro/index.html
COPY --from=web /web/dist/ /usr/share/nginx/web/
