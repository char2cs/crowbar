import SwiftUI

struct ChoiceLabel: View {
  let choice: Choice
  @Environment(SymbolShelf.self) private var shelf

  var body: some View {
    Label {
      Text(choice.title)
      choice.detail.map { Text($0) }
    } icon: {
      image.map { Image(uiImage: $0) }
    }
  }

  private var image: UIImage? {
    choice.icon.flatMap { shelf.image($0, side: SymbolSize.large) }
  }
}
