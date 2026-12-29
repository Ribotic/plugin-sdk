# The image of ribotic. It only copies: the programs of a signed release, on a base that
# has certificates and time zones, and no shell and no package manager. ../build.sh makes
# the build context.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
ARG TARGETPLATFORM

# /ribotic, for the plugins. Every user can write there, so that a new volume works with
# any --user. ribotic checks the signature of a plugin at each start. It is a tar because
# older versions of BuildKit do not set the mode of a directory that they copy.
ADD home.tar /
# RIBOTIC_IMAGE tells ribotic where it runs: it cannot update itself here, and accepts no
# keys of users unless RIBOTIC_ALLOW_TRUST is 1.
ENV RIBOTIC_HOME=/ribotic RIBOTIC_IMAGE=cli

COPY --chmod=0755 ${TARGETPLATFORM}/ribotic /usr/local/bin/ribotic

# The place for the files of the user.
WORKDIR /work
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/ribotic"]
