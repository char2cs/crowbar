import XCTest

@testable import Crowbar

final class SettingValueTests: XCTestCase {
  func testEachValueIsTheExampleOfTheContract() throws {
    let cases: [SettingValue] = [
      .toggle(true), .choice("dark"), .number(1.2), .text("main"), .texts(["src", "docs"]),
    ]
    let written = try cases.map { value in
      try JSONSerialization.jsonObject(with: JSONEncoder().encode(value)) as? NSDictionary
    }
    XCTAssertEqual(written, try Contract.list("values").map { $0 as? NSDictionary })
  }
}
