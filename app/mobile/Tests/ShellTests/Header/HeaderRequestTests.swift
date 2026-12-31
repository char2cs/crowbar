import XCTest

@testable import Crowbar

final class HeaderRequestTests: XCTestCase {
  func testTheButtonsAreThoseThatRustSends() throws {
    let request: HeaderRequest = try Contract.read("requests", "headerButtons")
    let button = HeaderItem(
      spot: "leading",
      frame: Frame(left: 12, top: 68, width: 44, height: 44),
      id: "back-thread",
      label: "Back",
      marks: [
        HeaderMark(symbol: "SidebarToggle", share: 0.25),
        HeaderMark(symbol: "CaretLeft", share: 0.75),
      ],
      states: [.selected]
    )
    XCTAssertEqual(request, HeaderRequest(buttons: [button]))
  }
}
