import SwiftUI
import UIKit

@MainActor
final class Sheets {
  private struct Open {
    let model: SheetModel
    let cover: Int
  }

  private let covers: Covers
  private let art: SheetArt
  private let say: Message.Say
  private let picks: Picks
  private var open: [String: Open] = [:]

  init(
    over covers: Covers,
    art: SheetArt,
    ticks: Ticks,
    say: @escaping Message.Say
  ) {
    self.covers = covers
    self.art = art
    self.say = { message in
      if SheetTap.isFelt(message) { ticks.play(.selection) }
      say(message)
    }
    picks = Picks(over: covers, say: say)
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
    let controller = UIHostingController(rootView: SheetView(model: model, art: art))
    request.sheet.style.dress(controller)
    let cover = covers.put(controller) { [weak self] in self?.left(id) }
    open[id] = Open(model: model, cover: cover)
  }

  func change(_ request: SheetRequest) {
    open[request.id]?.model.content = request.sheet
  }

  func close(_ id: String) {
    guard let sheet = open.removeValue(forKey: id) else { return }
    covers.take(sheet.cover)
  }

  private func leave(_ id: String) {
    guard open[id] != nil else { return }
    close(id)
    say(.closed(id: id))
  }

  private func left(_ id: String) {
    open[id] = nil
    say(.closed(id: id))
  }
}
