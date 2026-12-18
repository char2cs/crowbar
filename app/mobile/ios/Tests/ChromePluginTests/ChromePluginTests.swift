import WebKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

final class ChromePluginTests: XCTestCase {
  func testTheEntryPointBuildsTheChromePlugin() {
    XCTAssertTrue(initPlugin() is ChromePlugin)
  }

  func testLoadingMakesTheWebviewTransparent() {
    let webview = WKWebView()
    ChromePlugin().load(webview: webview)
    XCTAssertFalse(webview.isOpaque)
  }
}
