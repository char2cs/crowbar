FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive \
    LANG=C.UTF-8 \
    DISPLAY=:1 \
    RESOLUTION=1280x800x24 \
    VNC_PORT=5900 \
    NOVNC_PORT=6080

RUN apt-get update && apt-get install -y --no-install-recommends \
    xfce4 \
    xfce4-terminal \
    xvfb \
    x11vnc \
    x11-utils \
    dbus-x11 \
    python3-websockify \
    git \
    curl \
    wget \
    unzip \
    ca-certificates \
    sudo \
    && rm -rf /var/lib/apt/lists/*

ARG NOVNC_VERSION=1.5.0
RUN git clone --branch v${NOVNC_VERSION} --depth 1 \
    https://github.com/novnc/noVNC.git /opt/novnc \
    && ln -s /opt/novnc/vnc.html /opt/novnc/index.html

RUN apt-get update && apt-get install -y --no-install-recommends \
    libwebkit2gtk-4.1-dev \
    libayatana-appindicator3-dev \
    librsvg2-dev \
    libgtk-3-dev \
    libssl-dev \
    libxdo-dev \
    build-essential \
    file \
    patchelf \
    pkg-config \
    && rm -rf /var/lib/apt/lists/*

ARG GO_VERSION=1.26.12
RUN GOARCH_DEB="$(dpkg --print-architecture)" \
    && curl -fsSL https://go.dev/dl/go${GO_VERSION}.linux-${GOARCH_DEB}.tar.gz | tar -C /usr/local -xz
ENV PATH="/usr/local/go/bin:${PATH}"

ARG RUST_VERSION=1.90
ENV RUSTUP_HOME=/usr/local/rustup \
    CARGO_HOME=/usr/local/cargo \
    PATH="/usr/local/cargo/bin:${PATH}"
RUN curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | \
    sh -s -- -y --default-toolchain ${RUST_VERSION} --profile default \
    && rustup component add rustfmt clippy

RUN curl -fsSL https://bun.sh/install | bash
ENV PATH="/root/.bun/bin:${PATH}"

RUN curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg \
      | dd of=/usr/share/keyrings/githubcli-archive-keyring.gpg \
    && chmod go+r /usr/share/keyrings/githubcli-archive-keyring.gpg \
    && echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main" \
      > /etc/apt/sources.list.d/github-cli.list \
    && apt-get update && apt-get install -y --no-install-recommends gh \
    && rm -rf /var/lib/apt/lists/*

RUN curl -fsSL https://claude.ai/install.sh | bash
ENV PATH="/root/.local/bin:${PATH}"

RUN git config --global user.email "dev@crowbar.local" \
    && git config --global user.name "Crowbar Dev" \
    && git config --global init.defaultBranch main \
    && mkdir -p /root/dev/sample-project/src \
    && cd /root/dev/sample-project \
    && git init -q \
    && git config --local --add safe.directory /root/dev/sample-project \
    && echo "# Sample Project" > README.md \
    && echo "" >> README.md \
    && echo "A sample repository for testing Crowbar's Linux build inside the dev-linux box." >> README.md \
    && git add README.md \
    && git commit -q -m "Initial commit" \
    && echo "console.log('hello from sample-project')" > src/index.js \
    && git add src/index.js \
    && git commit -q -m "Add src/index.js" \
    && git checkout -q -b feature/sample-branch \
    && echo "// TODO: sample feature" >> src/index.js \
    && git add src/index.js \
    && git commit -q -m "Start feature work" \
    && git checkout -q main

WORKDIR /workspace

COPY tools/docker/dev-linux/start.sh /usr/local/bin/start.sh
RUN chmod +x /usr/local/bin/start.sh

EXPOSE 6080

ENTRYPOINT ["/usr/local/bin/start.sh"]
