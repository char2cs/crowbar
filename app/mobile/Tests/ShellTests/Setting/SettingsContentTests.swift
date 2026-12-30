import XCTest

@testable import Crowbar

final class SettingsContentTests: XCTestCase {
  private let settings = SettingsContent(
    pages: ["first", "second", "third"]
      .map { SettingsPage(id: $0, title: $0, detail: nil, sections: [], buttons: []) }
  )

  func testThePagesThatWereLeftAreToldFromTheTop() {
    let cases: [([String], [String])] = [
      (["second", "third"], []),
      (["second"], ["third"]),
      ([], ["third", "second"]),
    ]
    for (path, gone) in cases {
      XCTAssertEqual(settings.gone(from: path), gone)
    }
  }

  func testAPageIsFoundUntilItIsLeft() {
    let rest = settings.without(["third"])
    XCTAssertEqual(rest.pages.map(\.id), ["first", "second"])
    XCTAssertEqual(settings.page("third")?.id, "third")
    XCTAssertNil(rest.page("third"))
  }
}
