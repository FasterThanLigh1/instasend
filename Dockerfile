FROM node:24-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27-alpine AS server
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
COPY --from=web /src/server/webui/dist ./webui/dist
RUN CGO_ENABLED=0 go build -trimpath -o /instasend .

FROM scratch
COPY --from=server /instasend /instasend
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/instasend"]
