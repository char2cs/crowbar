import UIKit
import XCTest

@testable import Crowbar

final class SurroundingsViewTests: XCTestCase {
  @MainActor
  func testTheSameSurroundingsAreToldOnce() {
    let stage = Stage.lit()
    let rust = Rust()
    let view = SurroundingsView(in: stage.view, say: rust.say)
    view.safeAreaInsetsDidChange()
    NotificationCenter.default.post(
      name: UIAccessibility.reduceMotionStatusDidChangeNotification,
      object: nil
    )
    XCTAssertEqual(rust.told, [.surroundings(Surroundings(around: view))])
  }
}
