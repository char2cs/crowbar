import SwiftUI
import XCTest

@testable import Crowbar

final class ViewTypographyTests: XCTestCase {
  @MainActor
  func testAViewWithoutAStyleHasTheSizeOfTheBody() {
    let plain = Text("Crowbar").crowbarUI().height
    let body = Text("Crowbar").crowbarUI(.body, weight: .regular).height
    let heading = Text("Crowbar").crowbarHeading(size: 34, relativeTo: .body).height
    XCTAssertEqual(plain, body)
    XCTAssertLessThan(Text("Crowbar").crowbarUI(.caption).height, plain)
    XCTAssertGreaterThan(heading, plain)
  }
}

extension View {
  fileprivate var height: CGFloat {
    UIHostingController(rootView: self)
      .sizeThatFits(in: UIView.layoutFittingExpandedSize)
      .height
  }
}
