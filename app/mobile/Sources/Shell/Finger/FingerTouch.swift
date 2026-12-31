import UIKit

struct FingerTouch: Encodable, Equatable {
  private enum CodingKeys: String, CodingKey {
    case movement, across, along
    case place = "at"
  }

  let place: Spot
  let movement: Spot
  let across: Reach
  let along: Reach

  @MainActor
  init(
    at point: CGPoint,
    movement: CGPoint,
    in host: UIView
  ) {
    let scrollers = Self.scrollers(under: point, in: host)
    place = Spot(point)
    self.movement = Spot(movement)
    across = Reach(
      before: Self.most(scrollers) { $0.contentOffset.x + $0.adjustedContentInset.left },
      after: Self.most(scrollers) {
        $0.contentSize.width + $0.adjustedContentInset.right - $0.bounds.width
          - $0.contentOffset.x
      }
    )
    along = Reach(
      before: Self.most(scrollers) { $0.contentOffset.y + $0.adjustedContentInset.top },
      after: Self.most(scrollers) {
        $0.contentSize.height + $0.adjustedContentInset.bottom - $0.bounds.height
          - $0.contentOffset.y
      }
    )
  }

  @MainActor
  private static func most(
    _ scrollers: [UIScrollView],
    _ reach: @MainActor (UIScrollView) -> CGFloat
  ) -> Double {
    scrollers.map { Double(reach($0)) }.reduce(0, max)
  }

  @MainActor
  private static func scrollers(
    under point: CGPoint,
    in host: UIView
  ) -> [UIScrollView] {
    let touched = host.hitTest(point, with: nil)
    let around = touched.map { Array(sequence(first: $0) { $0.superview }) } ?? []
    return
      around
      .prefix { $0 !== host }
      .compactMap { $0 as? UIScrollView }
      .filter(\.isScrollEnabled)
  }
}
