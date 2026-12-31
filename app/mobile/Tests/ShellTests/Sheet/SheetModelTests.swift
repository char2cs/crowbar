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

  @MainActor
  func testAPageIsLeftOnlyAfterWhatIsWrittenOnItIsSaid() throws {
    let rust = Rust()
    let settings: SheetContent = try Contract.read("sheets", "settings")
    let model = SheetModel(settings, say: rust.say, pick: { _ in }, close: {})
    let draft = Draft()
    draft.follow(.text(TextSetting(id: "one", label: "One", text: "", placeholder: nil)))
    model.pen.take(draft)
    draft.text = "main"
    model.leave("agents")
    XCTAssertEqual(rust.told, [.set(id: "one", value: .text("main")), .leavePage(page: "agents")])
  }
}
