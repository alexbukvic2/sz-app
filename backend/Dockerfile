# Production image of the backend: `server` (HTTP API) and `server migrate up`.
# Build context is backend/. Generated code and migrations are committed and
# embedded, so the build needs nothing outside this folder.
# Keep in step with the toolchain line in go.mod.
FROM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
