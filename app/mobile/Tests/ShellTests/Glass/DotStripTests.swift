import XCTest

@testable import Crowbar

final class DotStripTests: XCTestCase {
  func testAStripIsReadIntoItsDots() throws {
    let text = """
      <svg viewBox="0 0 30 30"><circle cx="3" cy="9" r="2">\
      <animate values="0.15;1;0.15" dur="1.62s"/></circle></svg>
      """
    let strip = try XCTUnwrap(DotStrip(text))
    XCTAssertEqual(strip.side, 30)
    XCTAssertEqual(strip.duration, 1.62)
    XCTAssertEqual(strip.dots.map(\.frame), [CGRect(x: 1, y: 7, width: 4, height: 4)])
    XCTAssertEqual(strip.dots.map(\.shares), [[0.15, 1, 0.15]])
    XCTAssertEqual(strip.stillFrame, 1)
    XCTAssertNil(DotStrip("<html></html>"))
  }

  func testTheAppBringsEveryPatternARowCanHave() throws {
    let cases = try Contract.names("dotPatterns")
    for pattern in cases {
      let strip = DotStrip(in: .main, named: pattern)
      XCTAssertFalse(strip?.dots.isEmpty ?? true, pattern)
    }
    let brought = Bundle.main.urls(forResourcesWithExtension: "svg", subdirectory: nil) ?? []
    XCTAssertEqual(Set(brought.map { $0.deletingPathExtension().lastPathComponent }), cases)
  }

  func testTheAppBringsTheStrip() throws {
    let strip = try XCTUnwrap(DotStrip(in: .main))
    XCTAssertEqual(strip.dots.count, 25)
    XCTAssertEqual(Set(strip.dots.map(\.shares.count)), [18])
  }
}
