#!/usr/bin/env bash
set -euo pipefail

ipa=${1:?build-ipa.sh <out.ipa>}
: "${VERSION:?}" "${BUILD:?}" "${APPLE_TEAM_ID:?}" "${IOS_CERTIFICATE:?}" "${IOS_CERTIFICATE_PASSWORD:?}" "${IOS_MOBILE_PROVISION:?}"

mobile=$(cd "$(dirname "$0")/.." && pwd)
bundle=software.rabbyte.crowbar
work=$(mktemp -d "${RUNNER_TEMP:?}/ipa.XXXXXX")
keychain=$work/ios.keychain-db

searched=()
while IFS= read -r keychain_path; do
  searched+=("$keychain_path")
done < <(security list-keychains -d user | sed 's/^ *"\(.*\)"$/\1/')

leave() {
  security list-keychains -d user -s "${searched[@]}"
  security delete-keychain "$keychain" 2>/dev/null || true
}
trap leave EXIT

hold_certificate() {
  local password
  password=$(uuidgen)
  base64 --decode <<<"$IOS_CERTIFICATE" >"$work/certificate.p12"
  security create-keychain -p "$password" "$keychain"
  security set-keychain-settings -lut 21600 "$keychain"
  security unlock-keychain -p "$password" "$keychain"
  security import "$work/certificate.p12" -k "$keychain" -f pkcs12 -P "$IOS_CERTIFICATE_PASSWORD" \
    -T /usr/bin/codesign -T /usr/bin/security -T /usr/bin/productbuild
  : >"$work/certificate.p12"
  security set-key-partition-list -S apple-tool:,apple:,codesign: -s -k "$password" "$keychain" >/dev/null
  security list-keychains -d user -s "$keychain" "${searched[@]}"
}

identity_held() {
  security find-identity -v -p codesigning "$keychain" | sed -n 's/^ *1) \([0-9A-F]\{40\}\) .*/\1/p'
}

install_profile() {
  local uuid home
  base64 --decode <<<"$IOS_MOBILE_PROVISION" >"$work/app.mobileprovision"
  security cms -D -i "$work/app.mobileprovision" >"$work/profile.plist"
  uuid=$(/usr/libexec/PlistBuddy -c 'Print :UUID' "$work/profile.plist")
  for home in "$HOME/Library/MobileDevice" "$HOME/Library/Developer/Xcode/UserData"; do
    mkdir -p "$home/Provisioning Profiles"
    cp "$work/app.mobileprovision" "$home/Provisioning Profiles/$uuid.mobileprovision"
  done
  echo "$uuid"
}

write_export_options() {
  cat >"$work/export.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>method</key>
	<string>app-store-connect</string>
	<key>teamID</key>
	<string>$APPLE_TEAM_ID</string>
	<key>signingStyle</key>
	<string>manual</string>
	<key>signingCertificate</key>
	<string>$1</string>
	<key>provisioningProfiles</key>
	<dict>
		<key>$bundle</key>
		<string>$2</string>
	</dict>
	<key>manageAppVersionAndBuildNumber</key>
	<false/>
</dict>
</plist>
PLIST
}

hold_certificate
identity=$(identity_held)
[[ -n $identity ]] || { echo "IOS_CERTIFICATE holds no identity that can sign" >&2; exit 1; }
profile=$(install_profile)
[[ -n $profile ]] || { echo "IOS_MOBILE_PROVISION is not a provisioning profile" >&2; exit 1; }
write_export_options "$identity" "$profile"

make -C "$mobile" archive BUNDLE="$bundle" VERSION="$VERSION" BUILD="$BUILD" \
  TEAM="$APPLE_TEAM_ID" IDENTITY="$identity" PROFILE="$profile"
xcodebuild -exportArchive -archivePath "$mobile/xcode/build/Crowbar.xcarchive" \
  -exportPath "$work/export" -exportOptionsPlist "$work/export.plist"
cp "$work"/export/*.ipa "$ipa"
