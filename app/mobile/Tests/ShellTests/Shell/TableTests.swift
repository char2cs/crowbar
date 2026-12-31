import UIKit
import XCTest

@testable import Crowbar

final class TableTests: XCTestCase {
  private static let answers: Set<String> = ["drop", "elements", "row", "swipe"]

  @MainActor
  func testEachRequestOfTheContractHasOneThatDrawsIt() throws {
    let drawn = table(Stage.lit()).lines.kinds
    XCTAssertTrue(drawn.isDisjoint(with: Self.answers))
    XCTAssertEqual(drawn.union(Self.answers), try Contract.kinds("requests"))
  }

  @MainActor
  func testEachExampleIsReadAndAnythingElseIsRefused() throws {
    let table = table(Stage.lit())
    for kind in table.lines.kinds {
      XCTAssertNoThrow(try table.draw(Contract.example("requests", kind)), kind)
    }
    let cases = [#"{"kind":"unheard"}"#, #"{"kind":"tick"}"#, "{}", ""]
    for text in cases {
      XCTAssertThrowsError(try table.draw(Data(text.utf8)), text)
    }
  }

  @MainActor
  private func table(_ stage: Stage) -> Table {
    Table(
      Interface(
        in: stage.window,
        host: stage.host,
        camera: HandCamera(access: .denied).source,
        wire: Wire(ask: { _ in Data() }, say: { _ in })
      )
    )
  }
}
