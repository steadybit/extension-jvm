# syntax=docker/dockerfile:1

##
## Prepare: third-party runtimes and file capabilities. The extension itself is compiled by goreleaser
## (dockers_v2), which puts the binaries into the build context, one directory per platform.
##
FROM --platform=$BUILDPLATFORM debian:13-slim AS prepare

WORKDIR /app

RUN apt-get -qq update \
    && apt-get -qq install -y --no-install-recommends ca-certificates libcap2-bin gpg gpg-agent curl

ARG TARGETARCH
ARG TARGETPLATFORM
ARG RUNC_VERSION=v1.6.1
ARG CRUN_VERSION=1.30.1

# As of today the runc binary from debian is built using golang 1.19.8 and will be flagged by CVE scanners as vulnerable to several CVEs.
# We are dowonloading the runc binary from the official github release page and will use it instead of the one from the debian package.
# Keys and signatures are downloaded to files, not piped into gpg: curl can only discard a partial download before a retry if it wrote to a file.
RUN curl --proto "=https" --retry 5 --retry-all-errors -sfL -o ./runc https://github.com/opencontainers/runc/releases/download/$RUNC_VERSION/runc.$TARGETARCH \
    && curl --proto "=https" --retry 5 --retry-all-errors -sfL -o ./runc.keyring https://raw.githubusercontent.com/opencontainers/runc/refs/heads/main/runc.keyring \
    && curl --proto "=https" --retry 5 --retry-all-errors -sfL -o ./runc.asc https://github.com/opencontainers/runc/releases/download/$RUNC_VERSION/runc.$TARGETARCH.asc \
    && gpg --import ./runc.keyring \
    && gpg --verify ./runc.asc ./runc \
    && chmod a+x ./runc

RUN curl --proto "=https" --retry 5 --retry-all-errors -sfL -o ./crun https://github.com/containers/crun/releases/download/$CRUN_VERSION/crun-$CRUN_VERSION-linux-$TARGETARCH \
    && curl --proto "=https" --retry 5 --retry-all-errors -sfL -o ./crun.keyring https://github.com/giuseppe.gpg \
    && curl --proto "=https" --retry 5 --retry-all-errors -sfL -o ./crun.asc https://github.com/containers/crun/releases/download/$CRUN_VERSION/crun-$CRUN_VERSION-linux-$TARGETARCH.asc \
    && gpg --import ./crun.keyring \
    && gpg --verify ./crun.asc ./crun \
    && chmod a+x ./crun

COPY $TARGETPLATFORM/extension-jvm ./extension

#Ambient set of capabilities are not really working, therefore we set the capabilities on the binary directly. More on this: https://github.com/kubernetes/kubernetes/issues/56374
RUN setcap "cap_setuid,cap_setgid,cap_sys_admin,cap_dac_override,cap_sys_ptrace,cap_sys_resource+eip" ./extension

##
## Runtime
##
FROM debian:13-slim

ARG VERSION=unknown
ARG REVISION=unknown

LABEL "steadybit.com.discovery-disabled"="true"
LABEL "version"="${VERSION}"
LABEL "revision"="${REVISION}"
RUN echo "$VERSION" > /version.txt && echo "$REVISION" > /revision.txt

ARG USERNAME=steadybit
ARG USER_UID=10000
ARG USER_GID=$USER_UID
ARG TARGETARCH

ENV STEADYBIT_EXTENSION_NSMOUNT_PATH="/nsmount"

RUN groupadd --gid $USER_GID $USERNAME \
    && useradd --uid $USER_UID --gid $USER_GID -m $USERNAME

RUN apt-get -qq update \
    && apt-get -qq upgrade -y \
    && apt-get -y autoremove \
    && apt-get -qq install -y --no-install-recommends procps \
    && apt-get -y autoremove \
    && rm -rf /var/lib/apt/lists/*

COPY --from=prepare /app/runc /usr/sbin/runc
COPY --from=prepare /app/crun /usr/bin/crun

USER $USER_UID

WORKDIR /

COPY dist/nsmount.${TARGETARCH} /nsmount
COPY --from=prepare /app/extension /extension
COPY licenses /licenses
COPY --chown=$USER_UID:$USER_GID javaagents/download/target/javaagent /javaagent


ENV STEADYBIT_EXTENSION_JAVA_AGENT_PATH=/javaagent
EXPOSE 8085 8081

ENTRYPOINT ["/extension"]
