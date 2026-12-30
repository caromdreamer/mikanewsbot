FROM golang:1.23-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY sheet/*.go ./sheet/
RUN CGO_ENABLED=0 go build -o /out/mikanewsbot .

COPY config.yaml ./
RUN /out/mikanewsbot --check-public

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates tzdata && rm -rf /var/lib/apt/lists/*
ENV TZ=Asia/Seoul
WORKDIR /app/bin
COPY --from=build /out/mikanewsbot ./
COPY --from=build /src/config.yaml ./
ENTRYPOINT ["/app/bin/mikanewsbot"]
