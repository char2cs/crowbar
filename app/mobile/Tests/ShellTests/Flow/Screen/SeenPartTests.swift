import XCTest

final class SeenPartTests: XCTestCase {
  func testAValueEndsWhereAPersonStopsReading() {
    let cases = [
      ("", ""), ("\n", ""), ("One two", "One two"), ("One two\n\n", "One two"),
      ("One\n\nTwo, \n\u{FEFF}", "One\n\nTwo, "), ("One\n\u{200B}", "One"),
    ]
    for (value, want) in cases { XCTAssertEqual(SeenPart.read(value), want) }
  }
}
