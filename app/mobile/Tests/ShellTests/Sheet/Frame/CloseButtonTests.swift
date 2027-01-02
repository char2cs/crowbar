import SwiftUI
import XCTest

@testable import Crowbar

final class CloseButtonTests: XCTestCase {
  @MainActor
  func testAFingerHasRoomEnoughForIt() {
    let button = CloseButton {}.environment(SymbolShelf(.main))
    let size = UIHostingController(rootView: button)
      .sizeThatFits(in: UIView.layoutFittingExpandedSize)
    XCTAssertGreaterThanOrEqual(size.width, Metric.tapTarget)
    XCTAssertGreaterThanOrEqual(size.height, Metric.tapTarget)
  }
}
