@_cdecl("crowbar_chrome_dev_url")
func crowbarChromeDevURLStub(_ frontend: UnsafeRawPointer) -> UnsafePointer<CChar>? { nil }

@_cdecl("crowbar_chrome_font")
func crowbarChromeFontStub(
  _ index: Int,
  _ length: UnsafeMutablePointer<Int>
) -> UnsafePointer<UInt8>? { nil }

@_cdecl("crowbar_chrome_asset")
func crowbarChromeAssetStub(
  _ frontend: UnsafeRawPointer,
  _ path: UnsafePointer<CChar>,
  _ reply: UnsafeMutableRawPointer
) -> UnsafeMutablePointer<UInt8>? { nil }

@_cdecl("crowbar_chrome_asset_free")
func crowbarChromeAssetFreeStub(
  _ bytes: UnsafeMutablePointer<UInt8>,
  _ len: Int,
  _ mime: UnsafeMutablePointer<CChar>?
) {}
