# The image of ribotic for development: with a shell, git, the client of Docker, and
# ribotic-plugin to make and sign plugins. For production there is ../cli.
FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
ARG TARGETPLATFORM

# Every build takes the newest packages of this Alpine release, with their fixes. The
# server of VS Code needs libstdc++.
RUN apk upgrade --no-cache \
 && apk add --no-cache bash ca-certificates curl docker-cli docker-cli-buildx git jq libstdc++ openssh-client-default \
 && adduser -D -u 65532 -s /bin/bash nonroot \
 && install -d -m 0777 /ribotic \
 && install -d -o 65532 -g 65532 /work
# RIBOTIC_IMAGE tells ribotic where it runs: it cannot update itself here.
ENV RIBOTIC_HOME=/ribotic RIBOTIC_IMAGE=cli-dev

COPY --chmod=0755 ${TARGETPLATFORM}/ribotic ${TARGETPLATFORM}/ribotic-plugin /usr/local/bin/

WORKDIR /work
USER 65532:65532
# No entrypoint: CI systems and dev containers start their own commands.
CMD ["/bin/bash"]
