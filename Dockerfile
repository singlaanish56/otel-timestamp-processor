FROM golang:1.23-alpine as builder

WORKDIR /src

RUN go install go.opentelemetry.io/collector/cmd/builder@latest

COPY builder-config.yaml .

COPY timestampprocessor/ .

RUN /go/bin/builder --config=./builder-config.yaml

FROM scratch

COPY --from=builder /src/dist/otelcol-custom /otelcol-custom

EXPOSE 4318

ENTRYPOINT ["/otelcol-custom"]
