import WebKit

final class StubFrame: WKFrameInfo {
  enum Place { case top, nested }

  static let top = StubFrame(.top)
  static let nested = StubFrame(.nested)

  private let place: Place

  private init(_ place: Place) {
    self.place = place
    super.init()
  }

  override var isMainFrame: Bool { place == .top }
}
