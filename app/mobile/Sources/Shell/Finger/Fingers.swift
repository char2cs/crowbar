import UIKit

final class Fingers: NSObject, UIGestureRecognizerDelegate {
  let pan: UIPanGestureRecognizer
  private weak var host: UIViewController?
  private let answers: Answers
  private let tell: (Message) -> Void
  private var landed = CGPoint.zero
  private var covered = CGPoint.zero

  init(
    on host: UIViewController,
    pan: UIPanGestureRecognizer = UIPanGestureRecognizer(),
    answers: Answers,
    tell: @escaping (Message) -> Void
  ) {
    self.host = host
    self.pan = pan
    self.answers = answers
    self.tell = tell
    super.init()
    pan.addTarget(self, action: #selector(slide))
    pan.maximumNumberOfTouches = 1
    pan.delegate = self
    host.view.addGestureRecognizer(pan)
  }

  private var open: UIView? {
    host?.presentedViewController == nil ? host?.view : nil
  }

  func letGo() {
    pan.isEnabled = false
    pan.isEnabled = true
  }

  @objc func slide() {
    guard let view = host?.view, let slide = Slide(pan, after: covered, in: view) else { return }
    tell(.slide(slide))
  }

  func gestureRecognizer(
    _ gesture: UIGestureRecognizer,
    shouldReceive touch: UITouch
  ) -> Bool {
    let views = touch.view.map { Array(sequence(first: $0) { $0.superview }) } ?? []
    let isTaken = views.contains { $0 is NoteView || ($0 as? RunningCard)?.rest == .raised }
    guard let host = open, !isTaken else { return false }
    if gesture.numberOfTouches == 0 { landed = touch.location(in: host) }
    return true
  }

  func gestureRecognizerShouldBegin(_ gesture: UIGestureRecognizer) -> Bool {
    guard let host = open else { return false }
    covered = pan.translation(in: host)
    let now = gesture.location(in: host)
    let touch = FingerTouch(
      at: landed,
      movement: CGPoint(x: now.x - landed.x, y: now.y - landed.y),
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
