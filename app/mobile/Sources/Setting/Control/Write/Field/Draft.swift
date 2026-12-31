import Observation

@MainActor
@Observable
final class Draft {
  var text = ""
  @ObservationIgnored private var known = ""
  @ObservationIgnored private var place: WrittenPlace?

  func follow(_ place: WrittenPlace) {
    if self.place?.text != place.text { take(place.text) }
    self.place = place
  }

  func finish() -> Message? {
    guard let place, text != known else { return nil }
    let written = text
    take(place.isNew ? place.text : written)
    return place.write(written)
  }

  private func take(_ text: String) {
    self.text = text
    known = text
  }
}
