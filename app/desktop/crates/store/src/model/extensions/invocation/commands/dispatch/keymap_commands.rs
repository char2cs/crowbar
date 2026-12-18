use keymap::{ExtensionCommand, Opens};

use crate::extensions::declaration::declared::command::command_decl::CommandDecl;
use crate::extensions::declaration::views::entry_view::EntryView;
use crate::extensions::declaration::views::row::Row;

pub(crate) fn listed(
    rows: &[Row],
    entries: &[EntryView],
) -> Vec<ExtensionCommand> {
    entries
        .iter()
        .filter(|entry| entry.enabled_in(rows))
        .flat_map(|entry| {
            entry
                .commands
                .iter()
                .map(|decl| command_of(&entry.id, decl))
        })
        .collect()
}

fn command_of(
    extension: &str,
    decl: &CommandDecl,
) -> ExtensionCommand {
    ExtensionCommand {
        extension: extension.to_owned(),
        id: decl.id.clone(),
        chord: decl.keybinding.clone(),
        opens: opens_of(decl),
    }
}

fn opens_of(decl: &CommandDecl) -> Option<Opens> {
    let opens = decl.opens.as_ref()?;
    if !opens.ide_tab.is_empty() {
        return Some(Opens::IdeTab(opens.ide_tab.clone()));
    }
    (!opens.sidebar.is_empty()).then(|| Opens::Sidebar(opens.sidebar.clone()))
}

#[cfg(test)]
mod tests {
    use super::*;

    type Listed = (String, String, Option<Opens>);

    const ENTRIES: &str = r#"[
        {"id":"git","commands":[
            {"id":"git.openReview","opens":{"ideTab":"review"}},
            {"id":"git.showChanges","keybinding":"mod+3","opens":{"sidebar":"changes"}},
            {"id":"git.discard","opens":{"modal":"discard"}},
            {"id":"git.sync","keybinding":"mod+shift+g"}]},
        {"id":"dw","commands":[{"id":"dw.run"}]},
        {"id":"plain"}
    ]"#;

    fn rows(desired: [&str; 2]) -> Vec<Row> {
        let record = |id: &str, desired: &str| {
            serde_json::from_value(serde_json::json!({
                "id": id, "desired": desired, "state": "running", "version": "1"
            }))
            .unwrap()
        };
        [("git", desired[0]), ("dw", desired[1])]
            .iter()
            .map(|(id, desired)| Row::of(&record(id, desired), None, Vec::new(), None))
            .collect()
    }

    fn summary(commands: &[ExtensionCommand]) -> Vec<Listed> {
        commands
            .iter()
            .map(|command| {
                (
                    command.id.clone(),
                    command.chord.clone(),
                    command.opens.clone(),
                )
            })
            .collect()
    }

    #[test]
    fn an_enabled_extensions_commands_carry_their_chord_and_the_core_target_they_open() {
        let entries: Vec<EntryView> = serde_json::from_str(ENTRIES).unwrap();
        let listed = listed(&rows(["enabled", "disabled"]), &entries);
        let expected = vec![
            (
                "git.openReview".to_owned(),
                String::new(),
                Some(Opens::IdeTab("review".to_owned())),
            ),
            (
                "git.showChanges".to_owned(),
                "mod+3".to_owned(),
                Some(Opens::Sidebar("changes".to_owned())),
            ),
            ("git.discard".to_owned(), String::new(), None),
            ("git.sync".to_owned(), "mod+shift+g".to_owned(), None),
        ];
        assert_eq!(summary(&listed), expected);
        assert!(listed.iter().all(|command| command.extension == "git"));
    }

    #[test]
    fn a_disabled_extension_lists_nothing() {
        let entries: Vec<EntryView> = serde_json::from_str(ENTRIES).unwrap();
        let cases = [
            (["disabled", "enabled"], vec!["dw.run"]),
            (["disabled", "disabled"], vec![]),
        ];
        for (desired, ids) in cases {
            let listed = listed(&rows(desired), &entries);
            let named: Vec<&str> = listed.iter().map(|command| command.id.as_str()).collect();
            assert_eq!(named, ids, "{desired:?}");
        }
    }
}
