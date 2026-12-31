import XCTest

@testable import Crowbar

final class EntriesTests: XCTestCase {
  private struct Case {
    let texts: [String]
    let writtenIn: Int
    let removed: Int
    let left: [String]
    let said: [[String]]
  }

  @MainActor
  func testARemovedEntryStaysAwayWhateverIsBeingWritten() {
    let cases = [
      Case(texts: ["a", "b"], writtenIn: 0, removed: 0, left: ["b"], said: [["b"]]),
      Case(texts: ["a", "b"], writtenIn: 1, removed: 1, left: ["a"], said: [["a"]]),
      Case(texts: ["a", "b"], writtenIn: 1, removed: 0, left: ["b"], said: [["b"], ["new"]]),
      Case(texts: ["a", "b"], writtenIn: 0, removed: 1, left: ["a"], said: [["a"], ["new"]]),
      Case(texts: ["a", "a"], writtenIn: 0, removed: 0, left: ["a"], said: [["a"]]),
      Case(texts: ["a", "a"], writtenIn: 1, removed: 0, left: ["a"], said: [["a"], ["new"]]),
    ]
    for item in cases {
      let (rust, entries) = (Rust(), Entries())
      let pen = Pen(say: rust.say)
      entries.follow(setting(item.texts))
      let written = entries.list[item.writtenIn].draft
      pen.take(written)
      written.text = "new"
      entries.remove(entries.list[item.removed], from: pen)
      entries.follow(setting(item.left))
      pen.leave(written)
      XCTAssertEqual(rust.told, item.said.map { .set(id: "one", value: .texts($0)) })
    }
  }

  @MainActor
  func testAnEntryKeepsItsIdWhileOthersComeAndGo() {
    let entries = Entries()
    entries.follow(setting(["a", "b"]))
    let (first, second) = (entries.list[0].id, entries.list[1].id)
    let steps = [(["a", "c"], first), (["c"], second), (["c", "d"], second)]
    for (texts, top) in steps {
      entries.follow(setting(texts))
      XCTAssertEqual(entries.list.map(\.draft.text), texts)
      XCTAssertEqual(entries.list.first?.id, top)
      XCTAssertEqual(Set(entries.list.map(\.id)).count, texts.count)
    }
    XCTAssertEqual(entries.blank.text, "")
  }

  private func setting(_ texts: [String]) -> TextsSetting {
    TextsSetting(id: "one", label: "One", texts: texts, placeholder: nil)
  }
}
