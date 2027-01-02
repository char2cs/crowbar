use crate::session::chats::ProjectTree;
use crate::session::switcher::scope::ProjectId;
use crate::session::switcher::space::SpaceIcon;

pub trait ActiveSpace {
    fn active_project(&self) -> Option<ProjectId>;
    fn tree(
        &self,
        project: &ProjectId,
    ) -> ProjectTree;
    fn space_icon(
        &self,
        _project: &ProjectId,
    ) -> SpaceIcon {
        SpaceIcon::Default
    }
    fn space_theme(
        &self,
        _project: &ProjectId,
    ) -> Option<String> {
        None
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    #[test]
    fn only_the_active_space_holds_rows() {
        let data = DemoShell::reference();
        let active = data.active_project().expect("an active space");
        assert!(data.tree(&active).rows.len() > 1);
        assert_eq!(data.tree(&ProjectId::from("elsewhere")).rows.len(), 0);
        assert_eq!(data.space_icon(&active), SpaceIcon::Default);
        assert_eq!(data.space_theme(&active), None);
    }
}
