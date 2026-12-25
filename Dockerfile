FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/versemark ./cmd/versemark

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/versemark /usr/local/bin/versemark
USER nonroot:nonroot
EXPOSE 8774
ENTRYPOINT ["/usr/local/bin/versemark"]
CMD ["serve", "-demo", "-addr", "0.0.0.0:8774", "-listen-any"]
