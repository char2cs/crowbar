use slotview::{Action, Confirm, SpaceAction};

use crate::session::chats::RowId;
use crate::session::command::Command;
use crate::session::command::ask::NewEntry;
use crate::session::command::ask::Question;
use crate::session::command::clip_mode::ClipMode;
use crate::session::switcher::ProjectId;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Intent {
    HideSidebar,
    StartRename(RowId),
    RequestRemoval(RowId),
    RequestProjectRemoval(ProjectId),
    RenameSpace(ProjectId),
    ChangeSpaceIcon(ProjectId),
    OwnerActionIn(ProjectId, Box<SpaceAction>),
    NewFolderIn(ProjectId),
    Keep(RowId),
    ToggleFold(RowId),
    StartCreateSpace,
    StartFileRename(String),
    StartFileCreate { dir: String, entry: NewEntry },
    RequestFileDelete { path: String, is_dir: bool },
    ShowProperties(String),
    StageFile { path: String, mode: ClipMode },
    PasteFiles { dir: String },
    SelectFile(String),
    ToggleChangedFold(String),
    Ask(Question),
    Send(Command),
    SendOnceConfirmed(Box<(Confirm, Command)>),
}

impl Intent {
    #[must_use]
    pub fn row_item(
        row: &RowId,
        action: &Action,
    ) -> Self {
        let command = Command::RunRowAction {
            row: row.clone(),
            extension: action.extension.clone(),
            action: action.id.clone(),
        };
        match &action.confirm {
            Some(confirm) => Self::SendOnceConfirmed(Box::new((confirm.clone(), command))),
            None => Self::Send(command),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn planned(
        row: &RowId,
        action: &Action,
    ) -> (Command, bool) {
        match Intent::row_item(row, action) {
            Intent::Send(command) => (command, false),
            Intent::SendOnceConfirmed(asked) => (asked.1, true),
            other => panic!("unexpected {other:?}"),
        }
    }

    fn run_of(
        row: &RowId,
        action: &str,
    ) -> Command {
        Command::RunRowAction {
            row: row.clone(),
            extension: String::new(),
            action: action.to_owned(),
        }
    }

    fn declared(json: &str) -> Action {
        let listed = Action::read_all(&format!("[{json}]")).unwrap_or_default();
        let Some(action) = listed.into_iter().next() else {
            panic!("{json} declares an action");
        };
        action
    }

    const CASES: &[(&str, bool)] = &[
        (
            r#"{"id":"git.lock","placement":"menu","on":"always"}"#,
            false,
        ),
        (
            r#"{"id":"git.prune","placement":"menu","on":"always","confirm":{"title":"Prune?"}}"#,
            true,
        ),
    ];

    #[test]
    fn a_row_item_runs_at_once_unless_it_declares_a_confirm() {
        let row = RowId::from("r");
        for (json, asks) in CASES {
            let action = declared(json);
            let wanted = run_of(&row, &action.id);
            assert_eq!(planned(&row, &action), (wanted, *asks), "{json}");
        }
    }
}
