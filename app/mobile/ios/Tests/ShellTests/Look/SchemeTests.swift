import UIKit
import XCTest

@testable import Crowbar

final class SchemeTests: XCTestCase {
  func testTheSchemesAreThoseOfTheContractAndEachHasAStyle() throws {
    let cases: [(Scheme, UIUserInterfaceStyle)] = [
      (.auto, .unspecified), (.light, .light), (.dark, .dark),
    ]
    for (scheme, style) in cases {
      XCTAssertEqual(scheme.style, style)
    }
    XCTAssertEqual(Set(cases.map(\.0.rawValue)), try Contract.names("schemes"))
  }
}
