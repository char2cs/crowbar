import UIKit

final class NoteView: UIView {
  private static let below: CGFloat = 22
  private static let least: CGFloat = 44

  let card = GlassCard(comingFrom: NoteView.below)
  let words: NoteWords
  private let say: Message.Say
  private var id = ""

  init(
    strip: DotStrip?,
    say: @escaping Message.Say
  ) {
    words = NoteWords(strip)
    self.say = say
    super.init(frame: .zero)
    card.accessibilityIdentifier = "note"
    let dismissal = UIAccessibilityCustomAction(name: "Dismiss") { [weak self] _ in
      self?.dismiss()
      return true
    }
    card.accessibilityCustomActions = [dismissal]
    card.contentView.addSubview(words)
    addSubview(card)
    addGestureRecognizer(UIPanGestureRecognizer(target: self, action: #selector(drag)))
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  func show(_ note: Note) {
    id = note.id
    words.show(note)
    card.accessibilityLabel = note.label
  }

  func height(in width: CGFloat) -> CGFloat {
    max(Self.least, words.height(in: width))
  }

  func stand(in frame: CGRect) {
    bounds.size = frame.size
    center = CGPoint(x: frame.midX, y: frame.midY)
    card.stand(in: bounds)
    words.frame = card.contentView.bounds
    words.setNeedsLayout()
    words.layoutIfNeeded()
  }

  func leave() {
    guard card.isStanding else { return removeFromSuperview() }
    isUserInteractionEnabled = false
    card.leave { [self] in
      words.mark.spinner.rest()
      removeFromSuperview()
    }
  }

  func end(_ swipe: NoteSwipe) {
    guard swipe.takesAway else { return GlassMotion.play { [self] in transform = .identity } }
    dismiss()
    guard !UIAccessibility.isReduceMotionEnabled else { return }
    let room = superview?.bounds.size ?? bounds.size
    GlassMotion.play { [self] in move(by: swipe.exit(past: room)) }
  }

  @objc
  private func drag(_ pan: UIPanGestureRecognizer) {
    let swipe = NoteSwipe(
      travelled: pan.translation(in: superview),
      speed: pan.velocity(in: superview)
    )
    switch pan.state {
    case .changed: move(by: swipe.way)
    case .ended: end(swipe)
    case .cancelled, .failed: GlassMotion.play { [self] in transform = .identity }
    default: break
    }
  }

  private func move(by way: CGPoint) {
    transform = CGAffineTransform(translationX: way.x, y: way.y)
  }

  private func dismiss() {
    say(.dismissNote(id: id))
  }
}
