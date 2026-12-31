import UIKit

final class Fingers: NSObject, UIGestureRecognizerDelegate {
  let pan = UIPanGestureRecognizer()
  private weak var host: UIView?
  private let answers: Answers
  private let tell: (Message) -> Void

  init(
    on host: UIView,
    answers: Answers,
    tell: @escaping (Message) -> Void
  ) {
    self.host = host
    self.answers = answers
    self.tell = tell
    super.init()
    pan.addTarget(self, action: #selector(slide))
    pan.maximumNumberOfTouches = 1
    pan.delegate = self
    host.addGestureRecognizer(pan)
  }

  @objc private func slide() {
    guard let host, let slide = Slide(pan, in: host) else { return }
    tell(.slide(slide))
  }

  func gestureRecognizerShouldBegin(_ gesture: UIGestureRecognizer) -> Bool {
    guard let host else { return false }
    let moved = pan.translation(in: host)
    let now = pan.location(in: host)
    let touch = FingerTouch(
      at: CGPoint(x: now.x - moved.x, y: now.y - moved.y),
      speed: pan.velocity(in: host),
      in: host
    )
    return answers.read(Swipe.self, to: .findSwipe(touch))?.begins ?? false
  }

  func gestureRecognizer(
    _ gesture: UIGestureRecognizer,
    shouldBeRequiredToFailBy other: UIGestureRecognizer
  ) -> Bool {
    other is UIPanGestureRecognizer && other.view is UIScrollView
  }
}
