import WebKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

final class WeakMessageHandlerTests: XCTestCase {
  private enum Target { case retained, released }

  private struct Case {
    let target: Target
    let forwarded: Int
  }

  private let cases = [
    Case(target: .retained, forwarded: 1),
    Case(target: .released, forwarded: 0),
  ]

  func testMessagesReachTheTargetOnlyWhileItIsAlive() throws {
    for item in cases {
      var seen: [Any] = []
      var target: RecordingHandler? = RecordingHandler { seen.append($0) }
      let handler = WeakMessageHandler(try XCTUnwrap(target))
      if item.target == .released { target = nil }
      let message = StubMessage(body: "ping")
      handler.userContentController(WKUserContentController(), didReceive: message)
      XCTAssertEqual(seen.count, item.forwarded)
      withExtendedLifetime(target) {}
    }
  }
}
