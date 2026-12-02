FROM node:24-alpine AS frontend
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/index.html web/vite.config.js ./
COPY web/src/ ./src/
RUN npm run build

FROM golang:1.26.2-alpine AS backend
WORKDIR /src
COPY go.mod ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY web/embed.go ./web/
COPY --from=frontend /src/web/dist/ ./web/dist/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /dm ./cmd/dm

FROM scratch
COPY --from=backend /dm /dm
EXPOSE 80
ENTRYPOINT ["/dm", "-addr", ":80", "-answers", "/answers.json"]
