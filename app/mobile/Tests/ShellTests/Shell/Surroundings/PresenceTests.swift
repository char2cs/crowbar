import UIKit
import XCTest

@testable import Crowbar

final class PresenceTests: XCTestCase {
  @MainActor
  func testRustIsToldWhenTheAppGoesAndComesBack() {
    let rust = Rust()
    let presence = Presence(say: rust.say)
    let center = NotificationCenter.default
    center.post(name: UIApplication.didEnterBackgroundNotification, object: nil)
    center.post(name: UIApplication.willEnterForegroundNotification, object: nil)
    withExtendedLifetime(presence) { XCTAssertEqual(rust.told, [.leave, .return]) }
  }
}
