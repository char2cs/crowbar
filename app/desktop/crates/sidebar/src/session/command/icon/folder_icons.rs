use crate::session::command::icon::folder_icon::FolderIcon;
use crate::session::switcher::ProjectId;

pub trait FolderIcons {
    fn folder_icon(
        &self,
        project: &ProjectId,
        owner: &str,
    ) -> Option<FolderIcon>;
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    #[test]
    fn an_owner_offers_the_icon_editor_only_when_the_demo_declares_it() {
        let project = ProjectId::from("inv");
        let bare = DemoShell::reference();
        let owned = DemoShell::reference().with_git_owned_folder();
        assert_eq!(bare.folder_icon(&project, "git"), None);
        assert_eq!(
            owned.folder_icon(&project, "git").map(|icon| icon.action),
            Some("git.change-icon".to_owned())
        );
        assert_eq!(owned.folder_icon(&project, "other"), None);
    }
}
