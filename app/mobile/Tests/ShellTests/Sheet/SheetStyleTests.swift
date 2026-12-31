import UIKit
import XCTest

@testable import Crowbar

final class SheetStyleTests: XCTestCase {
  private struct Case {
    let style: SheetStyle
    let heights: Int
    let dims: Bool
  }

  @MainActor
  func testAStyleSaysHowHighASheetIsAndWhetherThePageBehindItIsDimmed() {
    let cases = [
      Case(style: .half, heights: 2, dims: true),
      Case(style: .full, heights: 1, dims: true),
      Case(style: .clear, heights: 2, dims: false),
    ]
    for item in cases {
      let controller = UIViewController()
      item.style.dress(controller)
      let sheet = controller.sheetPresentationController
      XCTAssertEqual(controller.modalPresentationStyle, .formSheet)
      XCTAssertEqual(sheet?.detents.count, item.heights)
      XCTAssertEqual(sheet?.largestUndimmedDetentIdentifier == nil, item.dims)
    }
  }
}
