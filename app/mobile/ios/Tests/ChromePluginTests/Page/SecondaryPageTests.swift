import WebKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

@available(iOS 26.0, *)
final class SecondaryPageTests: XCTestCase {
  func testThePageSharesTheMainStoreAndTakesTheGivenHandlers() {
    let frontend = UnsafeMutableRawPointer.allocate(byteCount: 1, alignment: 1)
    defer { frontend.deallocate() }
    let main = WKWebView()
    let controller = WKUserContentController()
    let handlers = SecondaryPage.Handlers(
      controller: controller,
      scheme: AppScheme(frontend: UnsafeRawPointer(frontend))
    )
    let page = SecondaryPage.make(like: main, fragment: "settings", handlers: handlers)
    XCTAssertTrue(page.configuration.websiteDataStore === main.configuration.websiteDataStore)
    XCTAssertTrue(page.configuration.userContentController === controller)
    XCTAssertFalse(page.isOpaque)
    XCTAssertEqual(page.backgroundColor, .clear)
    XCTAssertNil(page.url)
  }
}
