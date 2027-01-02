import SwiftUI

struct PlacesView: View {
  let places: PlacesContent
  let say: Message.Say
  let close: () -> Void

  var body: some View {
    NavigationStack {
      SheetList(title: places.title, close: close) { rows }
    }
  }

  @ViewBuilder private var rows: some View {
    if let note = places.note {
      Section { noted(note) }
    }
    Section {
      ChoiceRows(choices: places.places, chosen: places.chosen) { say(.pickPlace(place: $0)) }
    }
  }

  @ViewBuilder private func noted(_ note: PlacesContent.Note) -> some View {
    HStack {
      if note.busy { ProgressView() }
      Text(note.text)
    }
    if let retry = note.retry {
      Button(retry) { say(.retryPlaces) }
    }
  }
}
