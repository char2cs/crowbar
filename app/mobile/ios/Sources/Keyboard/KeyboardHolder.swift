import UIKit
import WebKit

enum KeyboardHolder: String, Encodable, CaseIterable {
  case gpui, web, sheet, nobody

  @MainActor
  init(under host: UIView) {
    guard let holder = Self.first(in: host) else {
      self = .sheet
      return
    }
    let around = sequence(first: holder) { $0.superview }
    self = around.contains { $0 is WKWebView } ? .web : .gpui
  }

  @MainActor
  private static func first(in view: UIView) -> UIView? {
    if view.isFirstResponder { return view }
    return view.subviews.lazy.compactMap { first(in: $0) }.first
  }
}
