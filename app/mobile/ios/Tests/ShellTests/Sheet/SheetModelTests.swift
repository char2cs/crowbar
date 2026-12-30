import XCTest

@testable import Crowbar

final class SheetModelTests: XCTestCase {
  @MainActor
  func testWhatASheetShowsCanChangeWhileItIsOpen() throws {
    let rust = Rust()
    let model = SheetModel(
      try Contract.read("sheets", "models"),
      say: rust.say,
      pick: { _ in },
      close: {}
    )
    let places: SheetContent = try Contract.read("sheets", "places")
    model.content = places
    model.say(.attach)
    XCTAssertEqual(model.content, places)
    XCTAssertEqual(rust.told, [.attach])
  }
}
