# Packages the binaries GoReleaser already built, so it is not meant for a plain `docker build`.
FROM scratch
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/awesome-ascii /usr/bin/awesome-ascii
WORKDIR /work
ENTRYPOINT ["/usr/bin/awesome-ascii"]
