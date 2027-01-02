import UIKit

@MainActor
final class CardDrag: NSObject, UIGestureRecognizerDelegate {
  let pan: UIPanGestureRecognizer
  private weak var card: RunningCard?
  private var pull: CardPull?
  private var scrolled: CGFloat = 0

  var isHeld: Bool { pull != nil }

  init(
    on card: RunningCard,
    pan: UIPanGestureRecognizer = UIPanGestureRecognizer()
  ) {
    self.card = card
    self.pan = pan
    super.init()
    pan.addTarget(self, action: #selector(drag))
    pan.maximumNumberOfTouches = 1
    pan.delegate = self
    card.surface.addGestureRecognizer(pan)
  }

  func hold(
    at progress: CGFloat,
    travel: CGFloat
  ) {
    let moved = pan.translation(in: card).y - scrolled
    pull = pull?.caught(at: progress, moved: moved, travel: travel)
  }

  @objc func drag() {
    guard let card else { return }
    switch pan.state {
    case .began: take(card)
    case .changed: follow(card)
    case .ended, .cancelled: release(card)
    default: break
    }
  }

  func gestureRecognizerShouldBegin(_ gesture: UIGestureRecognizer) -> Bool {
    let speed = pan.velocity(in: card)
    return abs(speed.y) > abs(speed.x)
  }

  func gestureRecognizer(
    _ gesture: UIGestureRecognizer,
    shouldBeRequiredToFailBy other: UIGestureRecognizer
  ) -> Bool {
    let isOwn = other.view === card?.surface || other.view === card?.list
    return other is UIPanGestureRecognizer && !isOwn
  }

  func gestureRecognizer(
    _ gesture: UIGestureRecognizer,
    shouldRecognizeSimultaneouslyWith other: UIGestureRecognizer
  ) -> Bool {
    other === card?.list.panGestureRecognizer
  }

  private func take(_ card: RunningCard) {
    scrolled = 0
    pull = card.grab()
  }

  private func follow(_ card: RunningCard) {
    guard let pull else { return }
    let moved = pan.translation(in: card).y
    let list = card.list
    let scrolls = list.contentSize.height > list.bounds.height
    let isListsStroke = list.contentOffset.y > 0 || moved < scrolled
    let isScrolling = card.progress >= 1 && scrolls && isListsStroke
    guard !isScrolling else {
      scrolled = moved
      return
    }
    card.stand(at: pull.progress(moved: moved - scrolled))
    if card.progress < 1 { list.contentOffset = .zero }
  }

  private func release(_ card: RunningCard) {
    guard let pull else { return }
    self.pull = nil
    guard card.list.contentOffset.y <= 0 else { return card.settle(to: .raised) }
    let speed = pan.velocity(in: card).y
    let next = pull.rest(speed: speed, at: card.progress)
    card.settle(to: next, push: pull.push(speed: speed, from: card.progress, to: next))
  }
}
