# The image of ribotic. It only copies: the programs of a signed release, on a base that
# has certificates and time zones, and no shell and no package manager. build.sh makes
# the build context: PLATFORM/ribotic, and the empty directory home/.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
ARG TARGETPLATFORM

# The plugins. Every user can write here, so that a new volume works with any --user.
# ribotic checks the signature of a plugin at each start.
COPY --chmod=0777 home /ribotic
ENV RIBOTIC_HOME=/ribotic

COPY --chmod=0755 ${TARGETPLATFORM}/ribotic /usr/local/bin/ribotic

# The place for the files of the user.
WORKDIR /work
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/ribotic"]
