use protocol::{PaneTypeId, Params};
use sidebar::DockSide;

use crate::error::Result;
use crate::panes::kinds::core_panes::{chat_params, chat_type};

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct DirectoryAsk {
    pub(crate) space: sidebar::ProjectId,
    pub(crate) folder: Option<sidebar::RowId>,
    pub(crate) extension: String,
    pub(crate) action: String,
    pub(crate) title: String,
    pub(crate) submit: String,
}

#[derive(Debug, PartialEq, Eq)]
pub(crate) enum SidebarAction {
    Open(PaneTypeId, Params),
    OpenSettings,
    EditTheme,
    ReopenClosedTab,
    SetSidebarSide(DockSide),
    OpenHosts,
    AddHost,
    OpenFile(String),
    PreviewFile(String),
    OpenReview(String),
    OwnerDirectory(DirectoryAsk),
    ChooseSpaceFolder(String),
    ImportBranches(String),
    Reveal(String),
    SetFileTreeFlag { key: &'static str, on: bool },
    NewThread(sidebar::ProjectId),
    Unserved,
}

pub(crate) fn action_for(command: &sidebar::Command) -> Result<SidebarAction> {
    match command {
        sidebar::Command::OpenRow(row) => Ok(SidebarAction::Open(
            chat_type()?,
            chat_params(row.as_str())?,
        )),
        sidebar::Command::OpenSettings => Ok(SidebarAction::OpenSettings),
        sidebar::Command::EditTheme => Ok(SidebarAction::EditTheme),
        sidebar::Command::ReopenClosedTab => Ok(SidebarAction::ReopenClosedTab),
        sidebar::Command::SetSidebarSide(side) => Ok(SidebarAction::SetSidebarSide(*side)),
        sidebar::Command::OpenHostSettings(_) => Ok(SidebarAction::OpenHosts),
        sidebar::Command::AddHost => Ok(SidebarAction::AddHost),
        sidebar::Command::OpenFile(path) => Ok(SidebarAction::OpenFile(path.clone())),
        sidebar::Command::PreviewFile(path) => Ok(SidebarAction::PreviewFile(path.clone())),
        sidebar::Command::OpenReview { path } => Ok(SidebarAction::OpenReview(path.clone())),
        owner @ sidebar::Command::OwnerAction { .. } => Ok(owner_action(owner)),
        sidebar::Command::ChooseSpaceFolder(host) => {
            Ok(SidebarAction::ChooseSpaceFolder(host.as_str().to_owned()))
        },
        sidebar::Command::ImportBranches(row) => {
            Ok(SidebarAction::ImportBranches(row.as_str().to_owned()))
        },
        sidebar::Command::RevealFile { path } => Ok(SidebarAction::Reveal(path.clone())),
        sidebar::Command::SetFileTreeFlag { flag, on } => Ok(SidebarAction::SetFileTreeFlag {
            key: flag.setting_key(),
            on: *on,
        }),
        sidebar::Command::NewThread(project) => Ok(SidebarAction::NewThread(project.clone())),
        _ => Ok(SidebarAction::Unserved),
    }
}

fn owner_action(command: &sidebar::Command) -> SidebarAction {
    let sidebar::Command::OwnerAction {
        space,
        folder,
        extension,
        action,
        values,
    } = command
    else {
        return SidebarAction::Unserved;
    };
    match &**values {
        sidebar::OwnerValues::Directory { title, submit } => {
            SidebarAction::OwnerDirectory(DirectoryAsk {
                space: space.clone(),
                folder: folder.clone(),
                extension: extension.clone(),
                action: action.clone(),
                title: title.clone(),
                submit: submit.clone(),
            })
        },
        sidebar::OwnerValues::Given(_) => SidebarAction::Unserved,
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Command, RowId};

    use super::*;

    fn review_case() -> (Command, SidebarAction) {
        let path = String::from("src/a.rs");
        let action = SidebarAction::OpenReview(path.clone());
        (Command::OpenReview { path }, action)
    }

    fn thread_case() -> (Command, SidebarAction) {
        let project = || sidebar::ProjectId::from("p");
        let command = Command::NewThread(project());
        (command, SidebarAction::NewThread(project()))
    }

    fn file_cases() -> [(Command, SidebarAction); 2] {
        let path = || String::from("src/a.rs");
        [
            (Command::OpenFile(path()), SidebarAction::OpenFile(path())),
            (
                Command::PreviewFile(path()),
                SidebarAction::PreviewFile(path()),
            ),
        ]
    }

    fn menu_cases() -> [(Command, SidebarAction); 5] {
        let right = DockSide::Right;
        [
            (Command::OpenSettings, SidebarAction::OpenSettings),
            (Command::EditTheme, SidebarAction::EditTheme),
            (Command::AddHost, SidebarAction::AddHost),
            (Command::ReopenClosedTab, SidebarAction::ReopenClosedTab),
            (
                Command::SetSidebarSide(right),
                SidebarAction::SetSidebarSide(right),
            ),
        ]
    }

    fn directory_case() -> (Command, SidebarAction) {
        let ask = DirectoryAsk {
            space: sidebar::ProjectId::from("p"),
            folder: None,
            extension: "git".into(),
            action: "git.add-repo".into(),
            title: "T".into(),
            submit: "S".into(),
        };
        let command = Command::OwnerAction {
            space: ask.space.clone(),
            folder: None,
            extension: ask.extension.clone(),
            action: ask.action.clone(),
            values: Box::new(sidebar::OwnerValues::Directory {
                title: ask.title.clone(),
                submit: ask.submit.clone(),
            }),
        };
        (command, SidebarAction::OwnerDirectory(ask))
    }

    fn cases() -> Vec<(Command, SidebarAction)> {
        vec![
            (
                Command::OpenRow(RowId::from("t1")),
                SidebarAction::Open(chat_type().unwrap(), chat_params("t1").unwrap()),
            ),
            thread_case(),
            review_case(),
            (
                Command::OpenHostSettings(sidebar::HostId::from("box")),
                SidebarAction::OpenHosts,
            ),
            (
                Command::ChooseSpaceFolder(sidebar::HostId::from("box")),
                SidebarAction::ChooseSpaceFolder("box".into()),
            ),
            directory_case(),
            (
                Command::ImportBranches(RowId::from("r")),
                SidebarAction::ImportBranches("r".into()),
            ),
            (
                Command::RevealFile {
                    path: "src/a.rs".into(),
                },
                SidebarAction::Reveal("src/a.rs".into()),
            ),
            (
                Command::SetFileTreeFlag {
                    flag: sidebar::FileTreeFlag::Gitignored,
                    on: false,
                },
                SidebarAction::SetFileTreeFlag {
                    key: "showGitignoredFilesInFileTree",
                    on: false,
                },
            ),
        ]
    }

    #[test]
    fn sidebar_commands_become_the_actions_the_shell_carries_out() {
        let others = file_cases().into_iter().chain(menu_cases());
        for (command, expected) in cases().into_iter().chain(others) {
            assert_eq!(action_for(&command).unwrap(), expected, "{command:?}");
        }
    }
}
