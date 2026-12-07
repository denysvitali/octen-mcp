# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X github.com/denysvitali/octen-mcp/cmd.version=${VERSION}" -o /octen-mcp .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /octen-mcp /octen-mcp
ENTRYPOINT ["/octen-mcp"]
