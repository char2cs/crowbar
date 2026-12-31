#!/usr/bin/env bash
set -euo pipefail

app=${1:?check-privacy.sh <Crowbar.app>}
called=$(xcrun nm -u "$app/Crowbar" | sed 's/.* //')
declared=$(plutil -extract NSPrivacyAccessedAPITypes json -o - "$app/PrivacyInfo.xcprivacy" |
  jq -r '.[] | select(.NSPrivacyAccessedAPITypeReasons | length > 0) | .NSPrivacyAccessedAPIType')
wrong=0

compare() {
  local kind=NSPrivacyAccessedAPICategory$1 uses says
  uses=$(grep -cxE "$2" <<<"$called" || true)
  says=$(grep -cx "$kind" <<<"$declared" || true)
  ((uses > 0 == says > 0)) && return
  echo "$kind: PrivacyInfo.xcprivacy declares it $says times and the app calls: $(grep -xE "$2" <<<"$called" | xargs)" >&2
  wrong=1
}

compare FileTimestamp '_(f|l)?stat|_fstatat|_(f|_)?getattrlist(at|bulk)?'
compare SystemBootTime '_mach_absolute_time'
compare DiskSpace '_f?stat(v)?fs'
compare UserDefaults '_OBJC_CLASS_[$]_NSUserDefaults'
exit "$wrong"
