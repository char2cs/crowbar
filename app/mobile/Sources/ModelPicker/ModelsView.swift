import SwiftUI

struct ModelsView: View {
  let models: ModelsContent
  let say: Message.Say
  let close: () -> Void
  @State private var query = ""

  var body: some View {
    NavigationStack {
      SheetList(title: models.title, close: close) { sections }
        .searchable(text: $query)
    }
  }

  @ViewBuilder private var sections: some View {
    ForEach(models.providers(matching: query)) { provider in
      ProviderSection(provider: provider, chosen: models.chosen(in: provider), say: say)
    }
    if query.isEmpty, !models.efforts.isEmpty { efforts }
    if query.isEmpty, !models.permissions.isEmpty { permissions }
  }

  private var permit: (String) -> Void { { say(.pickPermission(permission: $0)) } }

  private var efforts: some View {
    Section {
      EffortControl(levels: models.efforts, chosen: models.effort) { say(.pickEffort(effort: $0)) }
        .listRowInsets(EdgeInsets())
    } header: {
      SheetHeading(title: "Effort")
    }
  }

  private var permissions: some View {
    Section {
      ChoiceRows(choices: models.permissions, chosen: models.permission, choose: permit)
    } header: {
      SheetHeading(title: "Permissions")
    }
  }
}
