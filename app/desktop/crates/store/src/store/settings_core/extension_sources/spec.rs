use settings::ExtensionSpec;

use crate::extensions::{EntryView, HostExtensions, Installed, SettingDecl};

pub(super) fn spec_on(
    extensions: &HostExtensions,
    installed: &Installed,
    active: Option<&str>,
) -> ExtensionSpec {
    let is_reset =
        |decl: &SettingDecl| extensions.is_reset(&decl.key, decl.space_of(active).as_deref());
    match installed {
        Installed::Declared(entry) => spec_of(entry, is_reset),
        Installed::Unread(entry) => spec_of(entry, is_reset).undeclared(),
    }
}

pub(super) fn spec_of(
    entry: &EntryView,
    is_reset: impl Fn(&SettingDecl) -> bool,
) -> ExtensionSpec {
    let reset = entry.settings.iter().filter(|decl| is_reset(decl));
    let spec = entry.settings.iter().filter_map(SettingDecl::spec).fold(
        ExtensionSpec::new(&entry.id, &entry.name),
        ExtensionSpec::setting,
    );
    let spec = entry.commands.iter().fold(spec, |spec, command| {
        spec.command(&command.id, &command.title, &command.keybinding)
    });
    let spec = spec.reset_titles(reset.map(|decl| decl.heading().to_owned()));
    Some(entry.settings_page.as_str())
        .filter(|page| !page.is_empty())
        .into_iter()
        .fold(spec, ExtensionSpec::settings_page)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn flag(
        key: &str,
        title: &str,
    ) -> serde_json::Value {
        serde_json::json!({"key": key, "title": title, "type": "boolean", "default": true})
    }

    #[test]
    fn the_reset_settings_are_titled_for_the_pages_banner() {
        let settings = [
            flag("dw.fast", "Fast"),
            flag("dw.plain", ""),
            flag("dw.kept", "Kept"),
        ];
        let entry: EntryView =
            serde_json::from_value(serde_json::json!({"id": "dw", "settings": settings})).unwrap();
        let shown = spec_of(&entry, |decl| decl.key != "dw.kept");
        let expected =
            spec_of(&entry, |_| false).reset_titles(["Fast".to_owned(), "dw.plain".to_owned()]);
        assert_eq!(shown, expected);
    }

    #[test]
    fn an_entrys_settings_and_page_become_native_rows_and_a_webview_section() {
        let entry: EntryView = serde_json::from_str(
            r#"{"id":"dw","name":"Workflows","settings":[
                {"key":"dw.fast","title":"Fast","type":"boolean","default":true},
                {"key":"dw.odd","type":"object","default":{}}],
               "settingsPage":"ui/index.html#settings",
               "commands":[{"id":"dw.run","title":"Run","keybinding":"mod+4"}]}"#,
        )
        .unwrap();
        let schema = settings::schema_with_extensions(&[spec_of(&entry, |_| false)]).unwrap();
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
