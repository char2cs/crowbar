import XCTest

@testable import Crowbar

final class AnswersTests: XCTestCase {
  private struct Case {
    let answer: String
    let begins: Bool?
    let logged: [String]
  }

  @MainActor
  func testAnAnswerThatCannotBeReadIsLoggedWithTheKindOfItsQuestion() {
    let cases = [
      Case(answer: #"{"kind":"swipe","begins":true}"#, begins: true, logged: []),
      Case(answer: #"{"kind":"swipe"}"#, begins: nil, logged: ["findElements"]),
      Case(answer: "", begins: nil, logged: ["findElements"]),
    ]
    for item in cases {
      let rust = Rust(answering: Data(item.answer.utf8))
      var logged: [String] = []
      let answers = Answers(ask: rust.ask) { question, _ in logged.append(question) }
      XCTAssertEqual(answers.read(Swipe.self, to: .findElements)?.begins, item.begins)
      XCTAssertEqual(logged, item.logged)
      XCTAssertEqual(rust.told, [.findElements])
    }
  }
}
