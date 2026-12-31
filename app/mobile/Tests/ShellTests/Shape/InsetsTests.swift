import UIKit
import XCTest

@testable import Crowbar

final class InsetsTests: XCTestCase {
  func testEachSideKeepsItsPlace() throws {
    let insets = Insets(UIEdgeInsets(top: 1, left: 2, bottom: 3, right: 4))
    let written = try JSONSerialization.jsonObject(with: JSONEncoder().encode(insets))
    let sides: NSDictionary = ["top": 1, "left": 2, "bottom": 3, "right": 4]
    XCTAssertEqual(written as? NSDictionary, sides)
  }
}
