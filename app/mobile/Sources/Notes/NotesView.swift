import UIKit

final class NotesView: GlassLayer {
  private static let gap: CGFloat = 8

  private let strip: DotStrip?
  private let say: Message.Say
  private(set) var shown: [String: NoteView] = [:]

  init(
    over host: UIView,
    strip: DotStrip?,
    say: @escaping Message.Say
  ) {
    self.strip = strip
    self.say = say
    super.init(over: host)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  func follow(_ notes: [Note]) {
    for note in notes { view(of: note).show(note) }
    let places = places(of: notes)
    for (id, view) in shown where places[id] == nil {
      shown[id] = nil
      view.leave()
    }
    for (id, place) in places { stand(shown[id], in: place) }
  }

  private func view(of note: Note) -> NoteView {
    if let kept = shown[note.id] { return kept }
    let view = NoteView(strip: strip, say: say)
    addSubview(view)
    shown[note.id] = view
    return view
  }

  private func places(of notes: [Note]) -> [String: CGRect] {
    var bottoms: [Frame: CGFloat] = [:]
    return notes.reduce(into: [:]) { places, note in
      let area = note.area.rect
      let bottom = bottoms[note.area] ?? area.maxY
      let height = min(shown[note.id]?.height(in: area.width) ?? 0, area.height)
      guard bottom - height >= area.minY else { return }
      bottoms[note.area] = bottom - height - Self.gap
      places[note.id] = CGRect(
        x: area.minX,
        y: bottom - height,
        width: area.width,
        height: height
      )
    }
  }

  private func stand(
    _ view: NoteView?,
    in place: CGRect
  ) {
    guard let view else { return }
    guard !view.card.isStanding else {
      return GlassMotion.play { view.stand(in: place) }
    }
    UIView.performWithoutAnimation { view.stand(in: place) }
    view.card.come()
  }
}
