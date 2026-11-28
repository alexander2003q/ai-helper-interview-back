# The published ghcr.io/engineer-man/piston image currently ships empty
# sources, so the API is built from the upstream repository instead.
# Pinned to de2b365ac759670a3a0d13ea208a0869a92c7e64.
FROM buildpack-deps:buster AS isolate

RUN sed -i 's|deb.debian.org|archive.debian.org|g; s|security.debian.org|archive.debian.org|g' /etc/apt/sources.list && \
    sed -i '/buster-updates/d' /etc/apt/sources.list && \
    printf 'Acquire::Check-Valid-Until "false";\n' > /etc/apt/apt.conf.d/99no-check-valid && \
    apt-get update && \
    apt-get install -y --no-install-recommends git libcap-dev && \
    rm -rf /var/lib/apt/lists/* && \
    git clone https://github.com/envicutor/isolate.git /tmp/isolate/ && \
    cd /tmp/isolate && \
    git checkout af6db68042c3aa0ded80787fbb78bc0846ea2114 && \
    make -j$(nproc) install && \
    rm -rf /tmp/*

FROM node:15.10.0-buster-slim

ENV DEBIAN_FRONTEND=noninteractive

RUN sed -i 's|deb.debian.org|archive.debian.org|g; s|security.debian.org|archive.debian.org|g' /etc/apt/sources.list && \
    sed -i '/buster-updates/d' /etc/apt/sources.list && \
    printf 'Acquire::Check-Valid-Until "false";\n' > /etc/apt/apt.conf.d/99no-check-valid && \
    dpkg-reconfigure -p critical dash && \
    apt-get update && \
    apt-get install -y --no-install-recommends \
      git ca-certificates libxml2 gnupg tar coreutils util-linux libc6-dev \
      binutils build-essential locales libpcre3-dev libevent-dev libgmp3-dev \
      libncurses6 libncurses5 libedit-dev libseccomp-dev rename procps python3 \
      libreadline-dev libblas-dev liblapack-dev libarpack2-dev \
      libfftw3-dev libglpk-dev libqhull-dev libqrupdate-dev libsuitesparse-dev \
      libsundials-dev libpcre2-dev libcap-dev && \
    rm -rf /var/lib/apt/lists/*

RUN useradd -M piston
COPY --from=isolate /usr/local/bin/isolate /usr/local/bin
COPY --from=isolate /usr/local/etc/isolate /usr/local/etc/isolate

RUN sed -i '/en_US.UTF-8/s/^# //g' /etc/locale.gen && locale-gen

WORKDIR /piston_api
RUN git clone --depth 1 https://github.com/engineer-man/piston.git /tmp/piston && \
    git -C /tmp/piston fetch --depth 1 origin de2b365ac759670a3a0d13ea208a0869a92c7e64 && \
    git -C /tmp/piston checkout de2b365ac759670a3a0d13ea208a0869a92c7e64 && \
    cp /tmp/piston/api/package.json /tmp/piston/api/package-lock.json ./ && \
    npm install && \
    cp -a /tmp/piston/api/src ./src && \
    chmod +x src/docker-entrypoint.sh && \
    rm -rf /tmp/piston

RUN mkdir -p /piston && chown piston:piston /piston

CMD ["/piston_api/src/docker-entrypoint.sh"]
EXPOSE 2000
