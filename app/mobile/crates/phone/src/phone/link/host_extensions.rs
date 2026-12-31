use sidebar::{Error, RowId};
use store::SidebarCommands;
use store::extensions::RowOpening;
use threadview::Extensions;

#[derive(Debug)]
pub struct HostExtensions {
    pub commands: SidebarCommands,
}

impl Extensions for HostExtensions {
    fn row_opening(
        &self,
        action: (&RowId, &str, &str),
    ) -> Result<RowOpening, Error> {
        self.commands.row_opening(action)
    }

    fn dialog_gone(
        &self,
        dialog: (&str, &str),
    ) -> Option<String> {
        self.commands.modal_gone(dialog)
    }
}

#[cfg(test)]
mod tests {
    use store::Follower;

    use super::*;
    use crate::phone::shown::test_support::linked::linked;

    #[test]
    fn a_dialog_of_a_host_that_is_not_followed_is_gone() {
        let linked = linked(&["studio"]);
        let extensions = HostExtensions {
            commands: linked.store.commands(Follower::MAIN),
        };
        assert!(extensions.dialog_gone(("ghost", "git")).is_some());
        let opening = extensions.row_opening((&RowId::from("nowhere"), "git", "git.open"));
        assert!(opening.is_err());
    }
}
