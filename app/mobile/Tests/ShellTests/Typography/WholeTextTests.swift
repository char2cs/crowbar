import XCTest

@testable import Crowbar

final class WholeTextTests: XCTestCase {
  func testAnAddressMayBreakBeforeItsPortAndNowhereElse() {
    let cases = [
      ("localhost:50537", "localhost\u{200B}:50537"),
      ("On BOX:3737 now", "On BOX\u{200B}:3737 now"),
      ("0.0.0.0:80", "0.0.0.0:80"),
      ("Seen at 12:30", "Seen at 12:30"),
      ("Note: 500 files", "Note: 500 files"),
      ("a:123456", "a:123456"),
    ]
    for (text, breakable) in cases {
      XCTAssertEqual(WholeText.breakable(text), breakable, text)
    }
  }
}
