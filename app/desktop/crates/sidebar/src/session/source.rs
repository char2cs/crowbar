use crate::session::command::FolderIcons;
use crate::session::command::RowActions;
use crate::session::command::SpaceActions;
use crate::session::daemons::HostChoice;
use crate::session::daemons::ReviewWait;
use crate::session::lookup::FileAccess;
use crate::session::lookup::FileTreeViewSource;
use crate::session::lookup::FilesSource;
use crate::session::lookup::FolderSource;
use crate::session::lookup::SearchSource;
use crate::session::switcher::ActiveSpace;
use crate::session::switcher::CurrentChat;
use crate::session::switcher::ExtensionPanels;
use crate::session::switcher::HostSpaces;
use crate::session::switcher::PaneFocus;
use crate::session::switcher::Requests;
use crate::session::switcher::SpaceList;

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
        + SearchSource
{
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::HostId;
    use crate::session::switcher::ScopeSync;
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
