import XCTest

@testable import Crowbar

final class ThemeContentTests: XCTestCase {
  private struct Case {
    let textures: [String]
    let texture: String?
    let next: String?
  }

  func testTheTextureAfterTheLastIsTheFirst() {
    let cases = [
      Case(textures: ["grain", "sand"], texture: "grain", next: "sand"),
      Case(textures: ["grain", "sand"], texture: "sand", next: "grain"),
      Case(textures: ["grain", "sand"], texture: nil, next: "grain"),
      Case(textures: [], texture: nil, next: nil),
    ]
    for item in cases {
      let amount = ThemeAmount(value: 0, least: 0, most: 1, step: 1)
      let theme = ThemeContent(
        title: "Work",
        dots: [],
        strength: amount,
        textures: item.textures.map { Choice(id: $0, title: $0, detail: nil, icon: nil) },
        texture: item.texture,
        depth: amount,
        scheme: .auto,
        swatches: [],
        steps: []
      )
      XCTAssertEqual(theme.nextTexture, item.next)
    }
  }
}
