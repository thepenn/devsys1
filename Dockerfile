FROM node:20 as frontend
ENV WORKDIR /app
WORKDIR $WORKDIR
COPY web $WORKDIR
RUN cd /app && npm install --legacy-peer-deps --no-audit --no-fund --loglevel=error && npm run build:prod

FROM golang:1.24-alpine AS backend
ENV WORKDIR /app
WORKDIR $WORKDIR
COPY . $WORKDIR
RUN go mod tidy
ARG TARGETOS
ARG TARGETARCH
COPY --from=frontend /app/dist ./web/dist
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o main cmd/main.go

FROM alpine:latest
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend /app/main .
EXPOSE 8080
ENV TZ=Asia/Shanghai
CMD ["./main"]