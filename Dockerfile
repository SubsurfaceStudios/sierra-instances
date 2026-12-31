ARG TARGETOS
ARG TARGETARCH

ARG CREATED_ISO_TIMESTAMP
ARG SOURCE_SHA

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.25 AS build

WORKDIR /build/

# environment for go compiler
ENV CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH}

# install dependencies
COPY go.mod go.sum ./
RUN go mod download

# copy source
COPY config /build/config
COPY database /build/database
COPY internal /build/internal
COPY models /build/models
COPY responses /build/responses

# build
RUN go build -o instance-service /build/internal/api

# make the actual image
FROM gcr.io/distroless/base-debian12 AS image

WORKDIR /instances/

# copy built binary
COPY --from=build --chown=nonroot:nonroot /build/instance-service /instances/instance-service

# set up gin prod env
ENV GIN_MODE=release

# use non-root user
USER nonroot

# define the command to run the executable
ENTRYPOINT [ "/instances/instance-service" ]

# oci labels

LABEL "org.opencontainers.image.created"="${CREATED_ISO_TIMESTAMP}"
LABEL "org.opencontainers.image.authors"="Rose <rose@subsurface.dev>"
LABEL "org.opencontainers.image.url"="https://github.com/SubsurfaceStudios/sierra-instances/pkgs/container/sierra-instances"
LABEL "org.opencontainers.image.documentation"="https://github.com/SubsurfaceStudios/sierra-instances#readme"
LABEL "org.opencontainers.image.source"="https://github.com/SubsurfaceStudios/sierra-instances"
LABEL "org.opencontainers.image.revision"="${SOURCE_SHA}"
LABEL "org.opencontainers.image.vendor"="Subsurface Studios <devs@subsurface.dev>"
LABEL "org.opencontainers.image.title"="Sierra Instances Service"
LABEL "org.opencontainers.image.description"="Service for handling Instance operations (i.e matchmaking) for the game Sierra by Subsurface Studios."

# TODO
# LABEL "org.opencontainers.image.version" = "..."
# LABEL "org.opencontainers.image.licenses" = "..."
