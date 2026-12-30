use settings::ExtensionSpec;

use crate::extensions::{EntryView, HostExtensions, Row, SettingDecl};

pub(super) fn spec_on(
    extensions: &HostExtensions,
    (row, entries): (&Row, &[EntryView]),
    active: Option<&str>,
) -> ExtensionSpec {
    let is_reset =
        |decl: &SettingDecl| extensions.is_reset(&decl.key, decl.space_of(active).as_deref());
    spec_of((row, entries), is_reset)
}

pub(super) fn spec_of(
    (row, entries): (&Row, &[EntryView]),
    is_reset: impl Fn(&SettingDecl) -> bool,
) -> ExtensionSpec {
    let reset = row.settings.iter().filter(|decl| is_reset(decl));
    let spec = row.settings.iter().filter_map(SettingDecl::spec).fold(
        ExtensionSpec::new(&row.id, &row.name),
        ExtensionSpec::setting,
    );
    let commands = entries
        .iter()
        .filter(|entry| entry.id == row.id)
        .flat_map(|entry| &entry.commands);
    let spec = commands.fold(spec, |spec, command| {
        spec.command(&command.id, &command.title, &command.keybinding)
    });
    let spec = spec.reset_titles(reset.map(|decl| decl.heading().to_owned()));
    Some(row.settings_page.as_str())
        .filter(|page| !page.is_empty())
        .into_iter()
        .fold(spec, ExtensionSpec::settings_page)
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    fn flag(
        key: &str,
        title: &str,
    ) -> serde_json::Value {
        json!({"key": key, "title": title, "type": "boolean", "default": true})
    }

    fn row(record: serde_json::Value) -> Row {
        let record = serde_json::from_value(record).unwrap();
        Row::of(&record, None, Vec::new(), None)
    }

    #[test]
    fn the_reset_settings_are_titled_for_the_pages_banner() {
        let settings = [
            flag("dw.fast", "Fast"),
            flag("dw.plain", ""),
            flag("dw.kept", "Kept"),
        ];
        let listed = row(json!({
            "id": "dw", "desired": "enabled", "state": "running", "settings": settings
        }));
        let shown = spec_of((&listed, &[]), |decl| decl.key != "dw.kept");
        let expected = spec_of((&listed, &[]), |_| false)
            .reset_titles(["Fast".to_owned(), "dw.plain".to_owned()]);
        assert_eq!(shown, expected);
    }

    fn extension_with_settings() -> (Row, [EntryView; 1]) {
        let listed = row(json!({
            "id": "dw", "name": "Workflows", "desired": "enabled", "state": "running",
            "settings": [
                {"key": "dw.fast", "title": "Fast", "type": "boolean", "default": true},
                {"key": "dw.odd", "type": "object", "default": {}}
            ],
            "settingsPage": "ui/index.html#settings"
        }));
        let entry = serde_json::from_value(json!({
            "id": "dw",
            "commands": [{"id": "dw.run", "title": "Run", "keybinding": "mod+4"}]
        }))
        .unwrap();
        (listed, [entry])
    }

    #[test]
    fn a_records_settings_and_page_become_native_rows_and_a_webview_section() {
        let (listed, entries) = extension_with_settings();
        let spec = spec_of((&listed, &entries), |_| false);
        let schema = settings::schema_with_extensions(&[spec]).unwrap();
        let page = schema
            .pages()
            .iter()
            .find(|page| page.id().as_str() == "extension-dw")
            .unwrap();
        let webview = page.blocks().iter().find_map(|block| match block {
            settings::Block::Webview(section) => Some(section.entry().to_owned()),
            _ => None,
        });
        assert_eq!(webview.as_deref(), Some("ui/index.html#settings"));
        let rows = page
            .blocks()
            .iter()
            .filter(|block| matches!(block, settings::Block::Section(_)))
            .count();
        assert_eq!(rows, 1);
        let keys = schema
            .pages()
            .iter()
            .find(|page| page.id().as_str() == "keybindings")
            .unwrap();
        let Some(settings::Block::Shortcuts(group)) = keys.blocks().iter().rev().nth(1) else {
            panic!("the extension's shortcut group precedes the reset button");
        };
        assert_eq!(group.title(), "Workflows");
        assert_eq!(group.shortcuts()[0].command(), "dw.run");
    }
}
