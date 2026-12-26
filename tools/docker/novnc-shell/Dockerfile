FROM node:22-bookworm-slim AS tsserver
RUN npm install -g --no-fund --no-audit typescript@5.6.3 typescript-language-server@4.3.3

FROM ubuntu:24.04
ENV DEBIAN_FRONTEND=noninteractive LANG=C.UTF-8 TZ=UTC
COPY stage/crowbar-desktop.deb /tmp/crowbar-desktop.deb
RUN apt-get update && apt-get install -y --no-install-recommends \
      xvfb openbox x11vnc novnc websockify tini xdotool x11-utils procps git ca-certificates \
      python3 python3-xlib python3-numpy python3-pil \
      mesa-vulkan-drivers libvulkan1 libxkbcommon-x11-0 libxcb-xkb1 libfontconfig1 libasound2t64 \
      fonts-dejavu-core fonts-noto-color-emoji \
      xclip x11-xkb-utils dbus-daemon at-spi2-core python3-pyatspi ibus ibus-libpinyin ibus-gtk3 nodejs \
      fcitx5 fcitx5-pinyin fcitx5-frontend-gtk3 fonts-wqy-microhei python3-gi gir1.2-gtk-3.0 \
      xdg-desktop-portal xdg-desktop-portal-gtk gnome-keyring \
      /tmp/crowbar-desktop.deb \
    && rm -rf /var/lib/apt/lists/* /tmp/crowbar-desktop.deb \
    && userdel -r ubuntu && useradd -m -u 1000 -s /bin/bash user \
    && mkdir -p /opt/rig/git-bin \
    && mv /usr/bin/git /usr/bin/git-receive-pack /usr/bin/git-shell /usr/bin/git-upload-archive \
          /usr/bin/git-upload-pack /usr/bin/scalar /opt/rig/git-bin/
COPY stage/crowbar /opt/crowbar/
COPY stage/crowbar-api /opt/crowbar/crowbar-api.real
COPY stage/panes /opt/crowbar/panes
COPY rig/rig rig/rigx.py rig/rig-proxy.py rig/crowbar-api rig/rigapi.py rig/rigops.py rig/fixture-http.py \
     rig/a11y-dump.py rig/keyring-dump.py rig/clipowner.py rig/dragsource.py /opt/rig/bin/
COPY rig/points.conf rig/rc.xml /opt/rig/
COPY agent/scripted-agent /usr/local/bin/scripted-agent
COPY forge/forge /opt/rig/bin/forge
COPY agent/scripted.yaml agent/scripted-lite.yaml /opt/rig/agent/
COPY agent/scenarios /opt/rig/agent/scenarios
COPY seed /opt/rig/seed
COPY --from=tsserver /usr/local/lib/node_modules/typescript /usr/local/lib/node_modules/typescript
COPY --from=tsserver /usr/local/lib/node_modules/typescript-language-server /usr/local/lib/node_modules/typescript-language-server
COPY rig/gtk-settings.ini /home/user/.config/gtk-3.0/settings.ini
COPY rig/portals.conf /home/user/.config/xdg-desktop-portal/portals.conf
COPY rig/fcitx5 /home/user/.config/fcitx5
COPY index.html /usr/share/novnc/index.html
COPY entrypoint.sh /opt/rig/entrypoint.sh
RUN ln -sf /opt/rig/bin/crowbar-api /usr/bin/crowbar-api \
    && mkdir -p /home/user/.config/fcitx5/conf && mv /home/user/.config/fcitx5/xim.conf /home/user/.config/fcitx5/conf/ \
    && rm /usr/share/dbus-1/services/org.freedesktop.secrets.service \
          /usr/share/dbus-1/services/org.gnome.keyring.service \
          /usr/share/dbus-1/services/org.freedesktop.impl.portal.Secret.service \
    && ln -s /opt/rig/bin/rig /usr/local/bin/rig \
    && ln -s /opt/rig/bin/forge /usr/local/bin/glab && ln -s /opt/rig/bin/forge /usr/local/bin/gh \
    && ln -s ../lib/node_modules/typescript-language-server/lib/cli.mjs /usr/local/bin/typescript-language-server \
    && ln -s ../lib/node_modules/typescript/bin/tsserver /usr/local/bin/tsserver \
    && install -d -o user -g user /opt/rig/profiles \
    && chown -R user:user /home/user/.config
ENV PATH=/opt/rig/git-bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    HOME=/home/user DISPLAY=:1 CROWBAR_HOME=/home/user/.crowbar-rig NO_AT_BRIDGE=1 \
    ZED_ALLOW_EMULATED_GPU=1 WEBKIT_DISABLE_DMABUF_RENDERER=1 WEBKIT_DISABLE_COMPOSITING_MODE=1 \
    CROWBAR_PANES_DIR=/opt/crowbar/panes CROWBAR_API_BIN=/opt/rig/bin/crowbar-api
USER user
WORKDIR /home/user
RUN /opt/rig/seed/build.sh
EXPOSE 6080
ENTRYPOINT ["/usr/bin/tini", "--", "/opt/rig/entrypoint.sh"]
