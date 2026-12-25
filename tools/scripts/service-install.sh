#!/bin/sh
set -eu

ref=${1:?usage: service-install.sh <release-tag>}
port=${CROWBAR_PORT:-3737}
bin_dir=$HOME/.local/bin
bin=$bin_dir/crowbar

os=$(uname -s | tr '[:upper:]' '[:lower:]')
machine=$(uname -m)
if [ "$os" = darwin ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null)" = 1 ]; then
  machine=arm64
fi
case $os-$machine in
  linux-x86_64 | linux-amd64) arch=amd64 ;;
  linux-aarch64 | linux-arm64 | darwin-arm64) arch=arm64 ;;
  darwin-*) echo "unsupported Mac: Crowbar needs Apple silicon, this one is $machine" >&2; exit 1 ;;
  *) echo "unsupported platform: $os $machine" >&2; exit 1 ;;
esac

mkdir -p "$bin_dir"
curl -fsSL -o "$bin.new" "https://github.com/char2cs/crowbar/releases/download/$ref/crowbar-api-$os-$arch"
chmod +x "$bin.new"
mv -f "$bin.new" "$bin"

case $os in
  linux)
    unit_dir=$HOME/.config/systemd/user
    mkdir -p "$unit_dir"
    cat > "$unit_dir/crowbar.service" <<EOF
[Unit]
Description=Crowbar daemon

[Service]
ExecStart=$bin serve --host tcp://0.0.0.0:$port
Restart=on-failure

[Install]
WantedBy=default.target
EOF
    systemctl --user daemon-reload
    systemctl --user enable crowbar.service
    systemctl --user restart crowbar.service
    loginctl enable-linger "$(id -un)" 2>/dev/null || true
    ;;
  darwin)
    label=com.crowbar.daemon
    plist=$HOME/Library/LaunchAgents/$label.plist
    mkdir -p "$HOME/Library/LaunchAgents" "$HOME/Library/Logs"
    cat > "$plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>$label</string>
  <key>ProgramArguments</key>
  <array>
    <string>$bin</string>
    <string>serve</string>
    <string>--host</string>
    <string>tcp://0.0.0.0:$port</string>
  </array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardErrorPath</key><string>$HOME/Library/Logs/crowbar.log</string>
</dict>
</plist>
EOF
    domain=gui/$(id -u)
    launchctl bootout "$domain/$label" 2>/dev/null || true
    launchctl bootstrap "$domain" "$plist"
    ;;
esac

echo "Crowbar daemon running on port $port. Run 'crowbar pair' on this machine to get a pairing code."
