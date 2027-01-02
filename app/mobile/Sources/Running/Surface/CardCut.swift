import SwiftUI
import UIKit

@MainActor
enum CardCut {
  static func mask(for place: RunningPlace) -> CALayer? {
    let left = place.round.first ?? 0
    let right = place.round.last ?? 0
    let isRound = left > 0 || right > 0
    let isWhole = place.clip == place.page && !isRound
    guard !isWhole else { return nil }
    let page = UnevenRoundedRectangle(
      topLeadingRadius: left,
      bottomLeadingRadius: left,
      bottomTrailingRadius: right,
      topTrailingRadius: right,
      style: .circular
    )
    let seen = CGPath(rect: place.clip.rect, transform: nil)
    let cut = CAShapeLayer()
    cut.path = page.path(in: place.page.rect).cgPath.intersection(seen)
    return cut
  }
}
