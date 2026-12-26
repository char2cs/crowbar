import WebKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

@available(iOS 26.0, *)
final class PageChannelTests: XCTestCase {
  private enum Intercept { case pass, take }

  private struct Case {
    let body: [String: Any]
    let place: StubFrame.Place
    let intercept: Intercept
    let offered: Int
    let sent: [String]
  }

  private let cases = [
    Case(body: ["type": "tap"], place: .top, intercept: .pass, offered: 1, sent: ["tap"]),
    Case(body: ["type": "tap"], place: .top, intercept: .take, offered: 1, sent: []),
    Case(body: ["type": "ready"], place: .top, intercept: .pass, offered: 0, sent: []),
    Case(body: ["id": "a"], place: .top, intercept: .pass, offered: 0, sent: []),
    Case(body: ["type": "tap"], place: .nested, intercept: .pass, offered: 0, sent: []),
    Case(body: ["type": "tap"], place: .nested, intercept: .take, offered: 0, sent: []),
    Case(body: ["type": "ready"], place: .nested, intercept: .pass, offered: 0, sent: []),
  ]

  func testOnlyMainFrameMessagesBecomeIntentsUnlessFedOrIntercepted() {
    for item in cases {
      deliver(item)
    }
  }

  private func deliver(_ item: Case) {
    let log = IntentLog()
    let channel = PageChannel(
      handler: "chrome",
      feeds: ["ready": "setReady"],
      send: { log.record($0) }
    )
    var offered = 0
    channel.intercept = { _, _, _ in
      offered += 1
      return item.intercept == .take
    }
    let message = StubMessage(body: item.body, webView: WKWebView(), place: item.place)
    channel.userContentController(WKUserContentController(), didReceive: message)
    XCTAssertEqual(offered, item.offered)
    XCTAssertEqual(log.types, item.sent)
  }

  func testRenderingBeforeAnyPageIsReadyIsHarmless() {
    let channel = PageChannel(handler: "chrome", feeds: [:], send: { _ in })
    channel.render("{}", to: "setReady")
    XCTAssertNotNil(channel.controller())
  }
}
