FROM node:22-bookworm-slim AS build

WORKDIR /app

ENV CI=true
ENV NG_CLI_ANALYTICS=false

RUN npm install -g npm@11.21.3 --no-audit --no-fund

COPY package.json package-lock.json ./

RUN npm ci --no-audit --no-fund

COPY . .

RUN npm test && npm run build

FROM nginx:1.28-alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf

COPY --from=build /app/dist/tracker/browser/ /usr/share/nginx/html/

EXPOSE 80
