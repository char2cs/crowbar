use crate::shell::command::FolderIcons;
use crate::shell::command::RowActions;
use crate::shell::command::SpaceActions;
use crate::shell::daemons::HostChoice;
use crate::shell::daemons::ReviewWait;
use crate::shell::git::ChangesSource;
use crate::shell::listing::FileAccess;
use crate::shell::listing::FileTreeViewSource;
use crate::shell::listing::FilesSource;
use crate::shell::listing::FolderSource;
use crate::shell::search::SearchSource;
use crate::shell::switcher::ActiveSpace;
use crate::shell::switcher::CurrentChat;
use crate::shell::switcher::ExtensionPanels;
use crate::shell::switcher::HostSpaces;
use crate::shell::switcher::PaneFocus;
use crate::shell::switcher::Requests;
use crate::shell::switcher::SpaceList;

pub trait Source:
    SpaceList
    + HostSpaces
    + HostChoice
    + ReviewWait
    + ActiveSpace
    + Requests
    + PaneFocus
    + CurrentChat
    + ExtensionPanels
    + RowActions
    + FolderIcons
    + SpaceActions
    + FilesSource
    + FileTreeViewSource
    + FolderSource
    + FileAccess
    + ChangesSource
    + SearchSource
{
}

impl<T> Source for T where
    T: SpaceList
        + HostSpaces
        + HostChoice
        + ReviewWait
        + ActiveSpace
        + Requests
        + PaneFocus
        + CurrentChat
        + ExtensionPanels
        + RowActions
        + FolderIcons
        + SpaceActions
        + FilesSource
        + FileTreeViewSource
        + FolderSource
        + FileAccess
        + ChangesSource
        + SearchSource
{
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::HostId;
    use crate::shell::switcher::ScopeSync;
    use crate::test_support::DemoShell;

    #[test]
    fn the_active_project_is_one_the_data_lists() {
        let data = DemoShell::rich();
        let active = data.active_project().expect("an active project");
        assert!(data.projects().iter().any(|project| project.id == active));
    }

    #[test]
    fn a_loading_source_reports_pending_and_a_ready_one_ready() {
        let local = HostId::from("local");
        assert_eq!(DemoShell::loading().sync_on(&local), ScopeSync::Pending);
        assert_eq!(DemoShell::reference().sync_on(&local), ScopeSync::Ready);
    }
}
