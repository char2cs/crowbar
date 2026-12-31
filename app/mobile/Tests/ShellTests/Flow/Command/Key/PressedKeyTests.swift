import XCTest

final class PressedKeyTests: XCTestCase {
  func testAKeyIsOneCharacterOrHasAName() throws {
    let cases: [(key: String, want: PressedKey)] = [
      ("a", .letter("a")), ("é", .letter("é")), ("delete", .named(.delete)),
      ("up", .named(.upArrow)),
    ]
    for (key, want) in cases { XCTAssertEqual(try PressedKey(key), want, key) }
  }

  func testAnUnknownKeyIsAProblemThatNamesTheKnownOnes() throws {
    for key in ["", "ab", "Delete"] {
      XCTAssertTrue(try problem(with: key).contains("delete, escape"), key)
    }
  }

  private func problem(with key: String) throws -> String {
    do {
      return "\(try PressedKey(key))"
    } catch let problem as Problem {
      return problem.what
    }
  }
}
