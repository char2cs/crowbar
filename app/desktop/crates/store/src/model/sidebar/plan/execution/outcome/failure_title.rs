use sidebar::{Command, IconChoice, OwnerValues};

use crate::model::live::State;
use crate::model::sidebar::rows::spaces::kind::Kind;
use crate::model::sidebar::rows::spaces::target::resolve;

pub(crate) fn failure_title(
    state: &State,
    command: &Command,
) -> Option<String> {
    let title = match command {
        Command::Rename { row, .. } => rename_title(state, row.as_str())?,
        Command::CreateFolder(_) | Command::CreateNamedFolder { .. } => {
            "Failed to create folder".to_owned()
        },
        Command::CreateSpace { name, .. }
        | Command::CreateThemedSpace { name, .. }
        | Command::CreateSpaceWithIcon { name, .. } => {
            format!("Add \u{201c}{name}\u{201d} failed")
        },
        Command::SetSpaceIcon { icon, .. } => icon_title(icon).to_owned(),
        Command::NewThread(_)
        | Command::NewChat(_)
        | Command::NewTerminalThread(_)
        | Command::ComposeThread(_)
        | Command::Thread(_) => "New thread failed".to_owned(),
        Command::Dismiss(_) => "Dismiss".to_owned(),
        Command::MoveTo { .. } | Command::Drop { .. } => "Move".to_owned(),
        Command::CancelMove(_) => "Cancel move".to_owned(),
        Command::RenameProject { .. } => "Failed to rename space".to_owned(),
        Command::SetSpaceTheme { .. } => "Failed to change theme".to_owned(),
        Command::OwnerAction { action, values, .. } => owner_title(action, values),
        Command::RunRowAction { action, .. } | Command::RunHeldRowAction { action, .. } => {
            crate::model::sidebar::plan::execution::owner::owner_action::failure_title(action)
        },
        Command::CloseModal(close) => {
            crate::model::sidebar::plan::execution::owner::owner_action::failure_title(
                &close.action,
            )
        },
        _ => return None,
    };
    Some(title)
}

fn owner_title(
    action: &str,
    values: &OwnerValues,
) -> String {
    match values {
        OwnerValues::Icon(IconChoice::Set(icon)) => icon_title(icon).to_owned(),
        OwnerValues::Icon(IconChoice::Source(_)) => "Failed to fetch icon".to_owned(),
        _ => crate::model::sidebar::plan::execution::owner::owner_action::failure_title(action),
    }
}

fn icon_title(icon: &sidebar::SpaceIcon) -> &'static str {
    match icon {
        sidebar::SpaceIcon::Emoji(_) => "Failed to set emoji",
        sidebar::SpaceIcon::Default => "Failed to reset icon",
        sidebar::SpaceIcon::Image(_) => "Failed to set icon",
    }
}

fn rename_title(
    state: &State,
    row: &str,
) -> Option<String> {
    let noun = match resolve(state, row)?.kind {
        Kind::Folder => "folder",
        Kind::Chat => "chat",
    };
    Some(format!("Failed to rename {noun}"))
}

#[cfg(test)]
mod tests {
    use sidebar::{ProjectId, RowId};

    use super::*;
    use crate::test_support::state;

    #[test]
    fn each_command_fails_under_develops_title() {
        let (state, _) = state();
        let cases = [
            (
                Command::RenameProject {
                    project: ProjectId::from("p"),
                    name: "x".into(),
                },
                Some("Failed to rename space"),
            ),
            (
                Command::SetSpaceTheme {
                    project: ProjectId::from("p"),
                    theme: "{}".into(),
                },
                Some("Failed to change theme"),
            ),
            (Command::CreateFolder(None), Some("Failed to create folder")),
            (
                Command::NewThread(ProjectId::from("p")),
                Some("New thread failed"),
            ),
            (
                Command::ComposeThread(ProjectId::from("p")),
                Some("New thread failed"),
            ),
            (Command::CancelMove(RowId::from("b")), Some("Cancel move")),
            (Command::OpenSettings, None),
        ];
        for (command, title) in cases {
            let got = failure_title(&state, &command);
            assert_eq!(got.as_deref(), title, "{command:?}");
        }
    }

    #[test]
    fn a_rename_is_titled_by_the_kind_of_row() {
        let (state, _) = state();
        let rename = |row: &str| Command::Rename {
            row: RowId::from(row),
            name: "x".into(),
        };
        let cases = [
            ("f", Some("Failed to rename folder")),
            ("rdo", Some("Failed to rename folder")),
            ("t", Some("Failed to rename chat")),
            ("ghost", None),
        ];
        for (row, title) in cases {
            let got = failure_title(&state, &rename(row));
            assert_eq!(got.as_deref(), title, "{row}");
        }
    }
}
