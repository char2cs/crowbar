import UIKit

@MainActor
final class CardDrag: NSObject, UIGestureRecognizerDelegate {
  let pan: UIPanGestureRecognizer
  private weak var card: RunningCard?
  private var pull: CardPull?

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

  @objc func drag() {
    guard let card else { return }
    switch pan.state {
    case .began: pull = card.grab()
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
    other is UIPanGestureRecognizer && other.view !== card?.surface
  }

  private func follow(_ card: RunningCard) {
    guard let pull else { return }
    card.stand(at: pull.progress(moved: pan.translation(in: card).y))
  }

  private func release(_ card: RunningCard) {
    guard let pull else { return }
    self.pull = nil
    let speed = pan.velocity(in: card).y
    let next = pull.rest(speed: speed, at: card.progress)
    card.settle(to: next, push: pull.push(speed: speed, from: card.progress, to: next))
  }
}
