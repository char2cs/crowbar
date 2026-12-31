import UIKit
import XCTest

@testable import Crowbar

final class AnnouncerTests: XCTestCase {
  @MainActor
  func testNewsWaitsUntilNothingElseIsSpoken() {
    var posted: [NSAttributedString] = []
    Announcer { posted.append($0) }.say(AnnounceRequest(text: "Connected to Studio"))
    XCTAssertEqual(posted.map(\.string), ["Connected to Studio"])
    let priority = posted.first?
      .attribute(.accessibilitySpeechAnnouncementPriority, at: 0, effectiveRange: nil)
    XCTAssertEqual(priority as? UIAccessibilityPriority, .low)
  }
}
