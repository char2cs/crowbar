import UIKit

@MainActor
final class RowCarry: NSObject {
  private weak var host: UIView?
  private let pictures: RowPictures
  private let fingers: Fingers
  private let answers: Answers
  private let say: Message.Say
  private var row: HeldRow?
  private var picture: RowPicture?
  private var landing: CGRect?

  init(
    in host: UIView,
    pictures: RowPictures,
    fingers: Fingers,
    wire: Wire
  ) {
    self.host = host
    self.pictures = pictures
    self.fingers = fingers
    answers = Answers(ask: wire.ask)
    say = wire.say
    super.init()
    let drag = UIDragInteraction(delegate: self)
    drag.isEnabled = true
    host.addInteraction(drag)
    host.addInteraction(UIDropInteraction(delegate: self))
  }

  private func question(
    _ phase: Phase,
    at point: CGPoint
  ) -> Message? {
    guard let row else { return nil }
    return .carry(row: row.id, place: Spot(point), phase: phase)
  }

  private func ask(
    _ phase: Phase,
    at point: CGPoint
  ) -> RowDrop {
    guard let question = question(phase, at: point) else {
      return RowDrop(operation: .cancel, frame: nil)
    }
    return RowDrop.answer(to: question, from: answers)
  }

  private func tell(
    _ phase: Phase,
    at point: CGPoint
  ) {
    guard let question = question(phase, at: point) else { return }
    say(question)
  }

  private func land(after animator: any UIDragAnimating) {
    animator.addCompletion { [say] _ in say(.landed) }
  }

  private func callOff() {
    guard let row else { return }
    tell(.cancelled, at: CGPoint(x: row.frame.rect.midX, y: row.frame.rect.midY))
  }

  private func preview(onto frame: CGRect?) -> UITargetedDragPreview? {
    guard let host, let frame else { return nil }
    return picture?.preview(in: host, onto: frame)
  }
}

extension RowCarry: UIDragInteractionDelegate {
  func dragInteraction(
    _ interaction: UIDragInteraction,
    itemsForBeginning session: any UIDragSession
  ) -> [UIDragItem] {
    guard let host else { return [] }
    let finger = session.location(in: host)
    guard let found = RowReply.row(at: finger, in: host, from: answers), found.movable
    else { return [] }
    row = found
    picture = pictures.picture(of: found, in: host)
    return [UIDragItem(itemProvider: NSItemProvider())]
  }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    previewForLifting item: UIDragItem,
    session: any UIDragSession
  ) -> UITargetedDragPreview? {
    guard let host else { return nil }
    return picture?.preview(in: host)
  }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    willAnimateLiftWith animator: any UIDragAnimating,
    session: any UIDragSession
  ) { fingers.letGo() }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    prefersFullSizePreviewsFor session: any UIDragSession
  ) -> Bool { true }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    sessionWillBegin session: any UIDragSession
  ) {
    landing = nil
    guard let host else { return }
    tell(.began, at: session.location(in: host))
  }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    previewForCancelling item: UIDragItem,
    withDefault defaultPreview: UITargetedDragPreview
  ) -> UITargetedDragPreview? {
    guard let row else { return nil }
    let back = ask(.cancelled, at: CGPoint(x: row.frame.rect.midX, y: row.frame.rect.midY))
    return preview(onto: back.frame?.rect)
  }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    item: UIDragItem,
    willAnimateCancelWith animator: any UIDragAnimating
  ) { land(after: animator) }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    session: any UIDragSession,
    willEndWith operation: UIDropOperation
  ) {
    guard operation == .cancel || operation == .forbidden else { return }
    callOff()
  }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    session: any UIDragSession,
    didEndWith operation: UIDropOperation
  ) {
    row = nil
    picture = nil
    landing = nil
  }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    sessionIsRestrictedToDraggingApplication session: any UIDragSession
  ) -> Bool { true }
}

extension RowCarry: UIDropInteractionDelegate {
  func dropInteraction(
    _ interaction: UIDropInteraction,
    canHandle session: any UIDropSession
  ) -> Bool { session.localDragSession != nil && row != nil }

  func dropInteraction(
    _ interaction: UIDropInteraction,
    sessionDidUpdate session: any UIDropSession
  ) -> UIDropProposal {
    guard let host else { return UIDropProposal(operation: .cancel) }
    let drop = ask(.moved, at: session.location(in: host))
    let proposal = UIDropProposal(operation: drop.proposed)
    proposal.prefersFullSizePreview = true
    return proposal
  }

  func dropInteraction(
    _ interaction: UIDropInteraction,
    performDrop session: any UIDropSession
  ) {
    guard let host else { return }
    landing = ask(.ended, at: session.location(in: host)).frame?.rect
  }

  func dropInteraction(
    _ interaction: UIDropInteraction,
    item: UIDragItem,
    willAnimateDropWith animator: any UIDragAnimating
  ) { land(after: animator) }

  func dropInteraction(
    _ interaction: UIDropInteraction,
    previewForDropping item: UIDragItem,
    withDefault defaultPreview: UITargetedDragPreview
  ) -> UITargetedDragPreview? { preview(onto: landing) }
}
