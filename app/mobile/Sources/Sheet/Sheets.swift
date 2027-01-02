import SwiftUI
import UIKit

@MainActor
final class Sheets {
  private struct Open {
    let model: SheetModel
    let cover: Int
    let controller: UIViewController
  }

  private let covers: Covers
  private let art: SheetArt
  private let say: Message.Say
  private let picks: Picks
  private var open: [String: Open] = [:]

  init(
    over covers: Covers,
    art: SheetArt,
    picks: Picks,
    say: @escaping Message.Say
  ) {
    self.covers = covers
    self.art = art
    self.say = say
    self.picks = picks
  }

  func show(_ request: SheetRequest) {
    let id = request.id
    guard open[id] == nil else { return change(request) }
    let model = SheetModel(
      request.sheet,
      say: say,
      pick: { [picks] in picks.open($0) },
      close: { [weak self] in self?.leave(id) }
    )
    let view = SheetView(model: model, art: art)
    let controller = UIHostingController(rootView: view)
    request.sheet.style.dress(controller, showing: view)
    let cover = covers.put(controller) { [weak self] in self?.left(id) }
    open[id] = Open(model: model, cover: cover, controller: controller)
  }

  func change(_ request: SheetRequest) {
    guard let sheet = open[request.id], sheet.model.content != request.sheet else { return }
    let needsItsHeight = request.sheet.changesItsHeight(from: sheet.model.content)
    sheet.model.content = request.sheet
    guard needsItsHeight else { return }
    let shown = sheet.controller.sheetPresentationController
    shown?.animateChanges { shown?.invalidateDetents() }
  }

  func close(_ id: String) {
    guard let sheet = open.removeValue(forKey: id) else { return }
    sheet.model.pen.lift()
    covers.take(sheet.cover)
  }

  private func leave(_ id: String) {
    guard open[id] != nil else { return }
    close(id)
    say(.closed(id: id))
  }

  private func left(_ id: String) {
    open.removeValue(forKey: id)?.model.pen.lift()
    say(.closed(id: id))
  }
}
