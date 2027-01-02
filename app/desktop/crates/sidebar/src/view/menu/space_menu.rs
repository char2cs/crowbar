use slotview::{Action, ActionState, Menu, SpaceAction};

use crate::session::{Command, Intent, ProjectId, RowActions, SpaceActions, SpaceIcon};
use crate::view::menu::menu_entry::MenuEntry;

const RENAME_ICON: &str = "pencil-simple";
const CHANGE_ICON: &str = "image";
const NEW_FOLDER_ICON: &str = "folder-plus";
const DELETE_ICON: &str = "trash";

type Core = (&'static str, MenuEntry);

pub fn space_menu(
    data: &(impl RowActions + SpaceActions + ?Sized),
    project: &ProjectId,
) -> Vec<MenuEntry> {
    let offers_icon = data.serves(&Command::SetSpaceIcon {
        project: project.clone(),
        icon: SpaceIcon::Default,
    });
    let declared = data.space_actions(project);
    let states = data.space_action_states(project);
    composed(project, &declared, &states)
        .into_iter()
        .filter(|entry| offers_icon || !changes_icon(entry))
        .collect()
}

fn composed(
    project: &ProjectId,
    declared: &[SpaceAction],
    states: &[(String, ActionState)],
) -> Vec<MenuEntry> {
    let resolved: Vec<SpaceAction> = declared
        .iter()
        .filter_map(|item| resolved_item(item, states))
        .collect();
    let shown = SpaceAction::actions(&resolved);
    Menu::compose(core_entries(project), &shown, |(key, _)| key)
        .into_iter()
        .map(|entry| entry_of(entry, (project, &resolved)))
        .collect()
}

fn resolved_item(
    item: &SpaceAction,
    states: &[(String, ActionState)],
) -> Option<SpaceAction> {
    let own: Vec<ActionState> = states
        .iter()
        .filter(|(extension, _)| *extension == item.action.extension)
        .map(|(_, state)| state.clone())
        .collect();
    let action = Action::resolve_all(std::slice::from_ref(&item.action), &own, None).pop()?;
    let mut shown = item.clone();
    shown.action = action;
    Some(shown)
}

fn core_entries(project: &ProjectId) -> Vec<Core> {
    let id = || project.clone();
    vec![
        (
            "rename",
            MenuEntry::action("Rename", Intent::RenameSpace(id())).with_icon(RENAME_ICON),
        ),
        (
            "change-icon",
            MenuEntry::action("Change icon…", Intent::ChangeSpaceIcon(id())).with_icon(CHANGE_ICON),
        ),
        (
            "new-folder",
            MenuEntry::action("New Folder", Intent::NewFolderIn(id())).with_icon(NEW_FOLDER_ICON),
        ),
        ("separator", MenuEntry::Separator),
        (
            "delete",
            MenuEntry::action("Delete Space…", Intent::RequestProjectRemoval(id()))
                .with_icon(DELETE_ICON),
        ),
    ]
}

fn changes_icon(entry: &MenuEntry) -> bool {
    matches!(
        entry,
        MenuEntry::Action {
            intent: Intent::ChangeSpaceIcon(_),
            ..
        }
    )
}

fn entry_of(
    entry: Menu<Core>,
    (project, declared): (&ProjectId, &[SpaceAction]),
) -> MenuEntry {
    let item = |action: &Action| declared_entry(action, (project, declared));
    match entry {
        Menu::Core((_, entry)) => entry,
        Menu::Separator => MenuEntry::Separator,
        Menu::Action(action) => item(&action),
        Menu::Submenu { header, children } => MenuEntry::Submenu {
            label: header.label.clone(),
            icon: header.icon.clone(),
            entries: children.iter().map(item).collect(),
        },
    }
}

fn declared_entry(
    action: &Action,
    (project, declared): (&ProjectId, &[SpaceAction]),
) -> MenuEntry {
    let item = declared.iter().find(|item| {
        let found = &item.action;
        found.id == action.id && found.extension == action.extension
    });
    let entry = match item {
        Some(item) if action.enabled => MenuEntry::action(
            &action.label,
            Intent::OwnerActionIn(project.clone(), Box::new(item.clone())),
        ),
        _ => MenuEntry::unavailable(&action.label),
    };
    entry.declared_by(action)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    const PLAIN: &str = r#"[
        {"id":"x.first","placement":"menu","on":"always","label":"First","hold":true},
        {"id":"x.late","placement":"menu","on":"always","label":"Late","order":"before:delete"},
        {"id":"x.hover","placement":"hover","on":"always","label":"Hover"}
    ]"#;

    const GIT: &str = "git";
    const RELABELED: &str = "Prune all";

    fn declared(json: &str) -> Vec<SpaceAction> {
        SpaceAction::read_all(json)
            .unwrap_or_default()
            .into_iter()
            .map(|item| item.of_extension(GIT, "Git"))
            .collect()
    }

    fn labels(entries: &[MenuEntry]) -> Vec<&str> {
        entries
            .iter()
            .map(|entry| match entry {
                MenuEntry::Action { label, .. }
                | MenuEntry::Submenu { label, .. }
                | MenuEntry::Unavailable { label, .. } => label.as_str(),
                MenuEntry::Separator => "-",
            })
            .collect()
    }

    #[test]
    fn a_space_with_nothing_declared_offers_its_four_actions() {
        let entries = composed(&ProjectId::from("p"), &[], &[]);
        let wanted = ["Rename", "Change icon…", "New Folder", "-", "Delete Space…"];
        assert_eq!(labels(&entries), wanted);
    }

    #[test]
    fn a_declared_item_takes_the_place_its_order_names() {
        let git = DemoShell::reference()
            .with_git_space_actions()
            .space_actions(&ProjectId::from("p"));
        let cases = [
            (
                git,
                vec![
                    "Rename",
                    "Change icon…",
                    "Import a Repo…",
                    "New Folder",
                    "-",
                    "Delete Space…",
                ],
            ),
            (
                declared(PLAIN),
                vec![
                    "Rename",
                    "Change icon…",
                    "New Folder",
                    "-",
                    "Late",
                    "Delete Space…",
                    "-",
                    "First",
                ],
            ),
        ];
        for (items, wanted) in cases {
            let entries = composed(&ProjectId::from("p"), &items, &[]);
            assert_eq!(labels(&entries), wanted);
        }
    }

    #[test]
    fn a_declared_item_acts_on_its_space_with_the_item() {
        let items = declared(PLAIN);
        let entries = composed(&ProjectId::from("p"), &items, &[]);
        let sent = entries.iter().find_map(|entry| match entry {
            MenuEntry::Action { intent, label, .. } if label == "First" => Some(intent.clone()),
            _ => None,
        });
        let wanted = Intent::OwnerActionIn(ProjectId::from("p"), Box::new(items[0].clone()));
        assert_eq!(sent, Some(wanted));
        let harm: Vec<bool> = entries.iter().map(MenuEntry::is_destructive).collect();
        assert_eq!(harm, [false, false, false, false, false, true, false, true]);
    }

    const STATED_LIST: &str = r#"[
        {"id":"git.prune","placement":"menu","on":"stated","label":"Prune","confirm":{"title":"Prune {repo}?","confirmLabel":"Prune"}}
    ]"#;

    type Stated = (&'static str, &'static str, &'static [(&'static str, bool)]);

    const STATES: &[Stated] = &[
        (GIT, r"[]", &[]),
        (GIT, r#"[{"id":"git.prune"}]"#, &[("Prune", true)]),
        (
            GIT,
            r#"[{"id":"git.prune","label":"Prune all","enabled":false}]"#,
            &[(RELABELED, false)],
        ),
        ("flows", r#"[{"id":"git.prune"}]"#, &[]),
    ];

    fn pushed(
        extension: &str,
        json: &str,
    ) -> Vec<(String, ActionState)> {
        ActionState::read_all(json)
            .unwrap_or_default()
            .into_iter()
            .map(|state| (extension.to_owned(), state))
            .collect()
    }

    fn declared_shown(entries: &[MenuEntry]) -> Vec<(&str, bool)> {
        entries
            .iter()
            .filter_map(|entry| match entry {
                MenuEntry::Action { label, .. } => Some((label.as_str(), true)),
                MenuEntry::Unavailable { label, .. } => Some((label.as_str(), false)),
                _ => None,
            })
            .filter(|(label, _)| label.starts_with("Prune"))
            .collect()
    }

    #[test]
    fn a_stated_item_follows_the_states_of_its_own_extension() {
        for (extension, json, wanted) in STATES {
            let states = pushed(extension, json);
            let entries = composed(&ProjectId::from("p"), &declared(STATED_LIST), &states);
            assert_eq!(declared_shown(&entries), *wanted, "{extension} {json}");
        }
    }

    #[test]
    fn a_chosen_item_carries_its_resolved_confirm_and_label() {
        let pushed = pushed(
            GIT,
            r#"[{"id":"git.prune","label":"Prune all","params":[["repo","api"]]}]"#,
        );
        let entries = composed(&ProjectId::from("p"), &declared(STATED_LIST), &pushed);
        let sent = entries.iter().find_map(|entry| match entry {
            MenuEntry::Action {
                intent: Intent::OwnerActionIn(_, item),
                ..
            } => Some((item.action.label.clone(), item.action.confirm.clone())),
            _ => None,
        });
        let (label, confirm) = sent.expect("the item is listed");
        assert_eq!(label, RELABELED);
        assert_eq!(
            confirm.map(|confirm| confirm.title).as_deref(),
            Some("Prune api?")
        );
    }
}
