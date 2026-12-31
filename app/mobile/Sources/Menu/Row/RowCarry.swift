import UIKit

@MainActor
final class RowCarry: NSObject {
  private static let type = "software.rabbyte.crowbar.row"

  private weak var host: UIView?
  private let answers: Answers
  private let say: Message.Say
  private var row: HeldRow?

  init(
    in host: UIView,
    answers: Answers,
    say: @escaping Message.Say
  ) {
    self.host = host
    self.answers = answers
    self.say = say
    super.init()
    let drag = UIDragInteraction(delegate: self)
    drag.isEnabled = true
    host.addInteraction(drag)
    host.addInteraction(UIDropInteraction(delegate: self))
  }

  private func tell(
    _ phase: Phase,
    _ session: any UIDragDropSession
  ) {
    guard let row, let host else { return }
    let place = Spot(session.location(in: host))
    say(.carry(row: row.id, place: place, phase: phase))
  }
}

extension RowCarry: UIDragInteractionDelegate {
  func dragInteraction(
    _ interaction: UIDragInteraction,
    itemsForBeginning session: any UIDragSession
  ) -> [UIDragItem] {
    guard let host, let found = RowReply.row(at: session.location(in: host), from: answers),
      found.movable
    else { return [] }
    row = found
    let carried = NSItemProvider(item: found.id as NSString, typeIdentifier: Self.type)
    return [UIDragItem(itemProvider: carried)]
  }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    previewForLifting item: UIDragItem,
    session: any UIDragSession
  ) -> UITargetedDragPreview? {
    guard let row, let host, let lifted = RowPicture(row: row).preview(in: host) else {
      return nil
    }
    return UITargetedDragPreview(
      view: lifted.view,
      parameters: lifted.parameters,
      target: lifted.target
    )
  }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    sessionWillBegin session: any UIDragSession
  ) {
    for item in session.items { item.previewProvider = { nil } }
    tell(.began, session)
  }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    sessionDidMove session: any UIDragSession
  ) { tell(.moved, session) }

  func dragInteraction(
    _ interaction: UIDragInteraction,
    session: any UIDragSession,
    didEndWith operation: UIDropOperation
  ) {
    tell(operation == .cancel || operation == .forbidden ? .cancelled : .ended, session)
    row = nil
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
  ) -> UIDropProposal { UIDropProposal(operation: .move) }
}
