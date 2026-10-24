FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY api.inc /etc/nginx/conf.d/api.inc
COPY landing/ /usr/share/nginx/landing/
COPY app/ /usr/share/nginx/app/
