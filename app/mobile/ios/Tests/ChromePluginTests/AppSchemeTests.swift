import WebKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

final class AppSchemeTests: XCTestCase {
  private enum Order { case served, stoppedFirst }

  private struct Case {
    let order: Order
    let responses: Int
    let status: Int?
  }

  private let cases = [
    Case(order: .served, responses: 1, status: HTTPStatus.notFound),
    Case(order: .stoppedFirst, responses: 0, status: nil),
  ]

  private let address = URL(string: "tauri://localhost/index.html")

  func testMissingAssetsAnswerNotFoundUnlessTheTaskWasStopped() throws {
    let frontend = UnsafeMutableRawPointer.allocate(byteCount: 1, alignment: 1)
    defer { frontend.deallocate() }
    let scheme = AppScheme(frontend: UnsafeRawPointer(frontend))
    let view = WKWebView()
    for item in cases {
      let task = FakeSchemeTask(url: try XCTUnwrap(address))
      if item.order == .stoppedFirst { scheme.webView(view, stop: task) }
      scheme.webView(view, start: task)
      let responses = task.responses.compactMap { $0 as? HTTPURLResponse }
      XCTAssertEqual(responses.count, item.responses)
      XCTAssertEqual(responses.first?.statusCode, item.status)
    }
  }
}
