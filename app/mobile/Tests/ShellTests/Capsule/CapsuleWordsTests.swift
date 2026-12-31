import UIKit
import XCTest

@testable import Crowbar

final class CapsuleWordsTests: XCTestCase {
  @MainActor
  func testALongNameIsCutAndTheWordNever() throws {
    let example: CapsuleRequest = try Contract.read("requests", "capsule")
    for count in [1, 40] {
      let words = CapsuleWords(nil)
      words.show(
        CapsuleRequest(
          link: example.link,
          frame: example.frame,
          clip: example.clip,
          word: example.word,
          name: String(repeating: "Studio ", count: count),
          label: example.label
        )
      )
      let width = words.width(within: 360)
      XCTAssertEqual(width == 360, count > 1)
      words.frame = CGRect(x: 0, y: 0, width: width, height: 44)
      words.layoutIfNeeded()
      XCTAssertEqual(words.mark.frame, CGRect(x: 15, y: 12, width: 20, height: 20))
      XCTAssertEqual(words.word.frame.minX, 46, accuracy: 0.01)
      XCTAssertEqual(words.word.frame.width, words.word.intrinsicContentSize.width)
      XCTAssertLessThanOrEqual(words.name.frame.maxX, width - 20 + 1)
      XCTAssertEqual(words.name.frame.width < words.name.intrinsicContentSize.width, count > 1)
    }
  }
}
