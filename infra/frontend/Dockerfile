FROM node:22-alpine AS builder

WORKDIR /src

COPY frontend/package.json frontend/package-lock.json* ./
RUN npm install

COPY frontend/. .
RUN npm run generate

FROM nginx:1.27-alpine

COPY --from=builder /src/.output/public /usr/share/nginx/html
COPY infra/frontend/nginx/default.conf /etc/nginx/conf.d/default.conf

EXPOSE 80
