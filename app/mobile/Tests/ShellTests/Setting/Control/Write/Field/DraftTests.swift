import XCTest

@testable import Crowbar

final class DraftTests: XCTestCase {
  private struct Case {
    let place: WrittenPlace
    let left: String
  }

  @MainActor
  func testATextIsSaidOnceAndOnlyTheFieldForAnotherOneIsEmptyAgain() {
    let one = TextSetting(id: "one", label: "One", text: "", placeholder: nil)
    let many = TextsSetting(id: "one", label: "One", texts: ["src"], placeholder: nil)
    let cases = [
      Case(place: .text(one), left: "lib"),
      Case(place: .texts(many, place: 0), left: "lib"),
      Case(place: .texts(many, place: 1), left: ""),
    ]
    for item in cases {
      let draft = Draft()
      draft.follow(item.place)
      XCTAssertNil(draft.finish())
      draft.text = "lib"
      XCTAssertEqual(draft.finish(), item.place.write("lib"))
      XCTAssertEqual(draft.text, item.left)
      XCTAssertNil(draft.finish())
    }
  }

  @MainActor
  func testADraftFollowsRustButKeepsWhatIsWrittenWhileOtherTextsChange() {
    let draft = Draft()
    let before = TextsSetting(id: "one", label: "One", texts: ["src"], placeholder: nil)
    let after = TextsSetting(id: "one", label: "One", texts: ["src", "docs"], placeholder: nil)
    draft.follow(.texts(before, place: 0))
    draft.text = "lib"
    draft.follow(.texts(after, place: 0))
    XCTAssertEqual(draft.text, "lib")
    XCTAssertEqual(draft.finish(), .set(id: "one", value: .texts(["lib", "docs"])))
    draft.follow(.texts(after, place: 1))
    XCTAssertEqual(draft.text, "docs")
  }
}
