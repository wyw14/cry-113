FROM golang:1.26.2
ENV GOPROXY=off GOSUMDB=off
WORKDIR /workspace
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
RUN go build -mod=vendor -o /usr/local/bin/lngberth ./cmd/lngberth
EXPOSE 21213
CMD ["/usr/local/bin/lngberth", "-address", "0.0.0.0:21213", "-web", "/workspace/web", "-data", "/tmp/lngberth"]
