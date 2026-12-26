use sidebar::Command;

pub(super) fn serves(command: &Command) -> bool {
    let asks = matches!(
        command,
        Command::OwnerAction { values, .. } if values.asks()
    );
    !asks
        && !matches!(
            command,
            Command::OpenSettings
                | Command::EditTheme
                | Command::ReopenClosedTab
                | Command::SetSidebarSide(_)
                | Command::OpenHostSettings(_)
                | Command::AddHost
                | Command::OpenRow(_)
                | Command::EnterFolder(_)
                | Command::ChooseSpaceFolder(_)
                | Command::OpenFile(_)
                | Command::PreviewFile(_)
                | Command::RevealFile { .. }
                | Command::OpenAllFiles { .. }
                | Command::OpenTerminalAt { .. }
                | Command::UploadFile { .. }
                | Command::UploadPaths { .. }
                | Command::GenerateImage { .. }
                | Command::CreateEnvTemplate { .. }
                | Command::SetFileTreeFlag { .. }
        )
}

#[cfg(test)]
mod tests {
    use sidebar::{Command, ProjectId, RowId};

    use super::serves;

    #[test]
    fn the_shells_own_commands_are_not_served_here() {
        assert!(!serves(&Command::OpenSettings));
        assert!(!serves(&Command::ReopenClosedTab));
        assert!(!serves(&Command::AddHost));
        assert!(serves(&Command::RetryHost("box".into())));
        assert!(!serves(&Command::SetSidebarSide(sidebar::DockSide::Right)));
        assert!(!serves(&Command::OpenRow(RowId::from("x"))));
        assert!(!serves(&Command::EnterFolder(RowId::from("x"))));
        assert!(!serves(&Command::SetFileTreeFlag {
            flag: sidebar::FileTreeFlag::Hidden,
            on: false,
        }));
        assert!(serves(&Command::NewThread(ProjectId::from("p"))));
    }
}
