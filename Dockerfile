FROM golang:1.26 AS build
WORKDIR /src
COPY examples/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /course-server ./cmd/server
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /course-server /course-server
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/course-server"]
