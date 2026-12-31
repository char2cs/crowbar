import SwiftUI

struct AddView: View {
  let add: AddContent
  let say: Message.Say
  let pick: (AddSource) -> Void
  let close: () -> Void
  @Environment(Look.self) private var look
  @Environment(SheetRoom.self) private var room

  var body: some View {
    NavigationStack { list }
  }

  private var list: some View {
    SheetList(title: add.title, close: close) {
      sources
      if !add.files.isEmpty { files }
    }
    .safeAreaInset(edge: .bottom, spacing: 0) { foot }
    .onScrollGeometryChange(for: CGFloat.self) { list in
      list.contentSize.height + list.contentInsets.top + list.contentInsets.bottom
    } action: { _, height in
      room.need(height)
    }
  }

  private var sources: some View {
    Section {
      ForEach(add.sources) { AddSourceRow(source: $0, pick: pick) }
    } footer: {
      add.note.map(quiet)
    }
  }

  private var files: some View {
    Section {
      ForEach(add.files) { AddFileRow(file: $0, say: say) }
    }
  }

  private var foot: some View {
    VStack(spacing: Spacing.small) {
      add.hint.map(quiet)
      PartButton(button: add.attach) { say(.attach) }
        .controlSize(.large)
        .buttonSizing(.flexible)
    }
    .padding(.horizontal, Spacing.large)
    .padding(.vertical, Spacing.small)
    .background(look.surface)
  }

  private var quiet: (String) -> AnyView {
    { AnyView(Text($0).crowbarUI(.footnote).foregroundStyle(look.quiet)) }
  }
}
