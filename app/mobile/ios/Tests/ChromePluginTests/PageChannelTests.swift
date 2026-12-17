import WebKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

@available(iOS 26.0, *)
final class PageChannelTests: XCTestCase {
  private enum Intercept { case pass, take }

  private struct Case {
    let body: [String: Any]
    let intercept: Intercept
    let sent: [String]
  }

  private let cases = [
    Case(body: ["type": "tap", "id": "a"], intercept: .pass, sent: ["tap"]),
    Case(body: ["type": "tap", "id": "a"], intercept: .take, sent: []),
    Case(body: ["type": "ready"], intercept: .pass, sent: []),
    Case(body: ["id": "a"], intercept: .pass, sent: []),
  ]

  func testPageMessagesBecomeIntentsUnlessFedOrIntercepted() {
    for item in cases {
      let log = IntentLog()
      let channel = PageChannel(
        handler: "chrome",
        feeds: ["ready": "setReady"],
        send: { log.record($0) }
      )
      channel.intercept = { _, _, _ in item.intercept == .take }
      let message = StubMessage(body: item.body, webView: WKWebView())
      channel.userContentController(WKUserContentController(), didReceive: message)
      XCTAssertEqual(log.types, item.sent)
    }
  }

  func testRenderingBeforeAnyPageIsReadyIsHarmless() {
    let channel = PageChannel(handler: "chrome", feeds: [:], send: { _ in })
    channel.render("{}", to: "setReady")
    XCTAssertNotNil(channel.controller())
  }
}
