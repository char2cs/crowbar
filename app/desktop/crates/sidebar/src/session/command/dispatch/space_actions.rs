use slotview::{ActionState, SpaceAction};

use crate::session::switcher::ProjectId;

pub trait SpaceActions {
    fn space_actions(
        &self,
        project: &ProjectId,
    ) -> Vec<SpaceAction>;

    fn space_action_states(
        &self,
        _project: &ProjectId,
    ) -> Vec<(String, ActionState)> {
        Vec::new()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    #[test]
    fn a_space_declares_nothing_until_an_extension_does() {
        let project = ProjectId::from("inv");
        let bare = DemoShell::reference().space_actions(&project);
        let git = DemoShell::reference()
            .with_git_space_actions()
            .space_actions(&project);
        assert_eq!((bare.len(), git.len()), (0, 1));
        assert_eq!(DemoShell::reference().space_action_states(&project), []);
    }
}
