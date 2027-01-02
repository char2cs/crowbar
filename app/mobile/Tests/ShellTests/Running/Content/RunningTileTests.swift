import XCTest

@testable import Crowbar

final class RunningTileTests: XCTestCase {
  func testEveryTileToneAndFontOfTheContractIsRead() throws {
    let tiles = try Contract.examples("runningTiles")
      .map {
        try JSONDecoder().decode(RunningTile.self, from: $0)
      }
    XCTAssertEqual(tiles.count, RunningTile.variants.kinds.count)
    XCTAssertEqual(
      Set(RunningPart.Tone.allCases.map(\.rawValue)),
      try Contract.names("runningTones")
    )
    XCTAssertEqual(
      Set(RunningPart.Face.allCases.map(\.rawValue)),
      try Contract.names("runningFonts")
    )
  }
}
