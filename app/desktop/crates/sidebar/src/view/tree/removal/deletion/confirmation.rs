use crate::session::Command;
use crate::session::ProjectId;
use crate::view::tree::removal::deletion::removal_kind::RemovalKind;

const SPACE_LEAD: &str = "Everything inside it will be deleted. Every worktree Crowbar \
     created for its repositories is removed from disk. Repositories you imported are \
     unregistered — the folders you originally pointed Crowbar at are left where they are.";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Confirmation {
    pub project: ProjectId,
    pub(crate) kind: RemovalKind,
    pub(crate) label: String,
}

impl Confirmation {
    pub fn title(&self) -> String {
        format!("Delete {} “{}”?", self.kind.noun(), self.label)
    }

    pub fn lead(&self) -> &'static str {
        SPACE_LEAD
    }

    pub fn command(&self) -> Command {
        Command::DeleteProject(self.project.clone())
    }

    pub fn confirm_label(&self) -> String {
        format!("Delete {}", self.kind.noun())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn space() -> Confirmation {
        Confirmation {
            project: ProjectId::from("p"),
            kind: RemovalKind::Project,
            label: "demo".into(),
        }
    }

    #[test]
    fn a_space_confirmation_names_the_noun_and_says_everything_inside_goes() {
        let confirmation = space();
        assert_eq!(confirmation.title(), "Delete space “demo”?");
        assert_eq!(confirmation.confirm_label(), "Delete space");
        assert!(
            confirmation.lead().ends_with(
                "the folders you originally pointed Crowbar at are left where they are."
            )
        );
        assert_eq!(
            confirmation.command(),
            Command::DeleteProject(ProjectId::from("p"))
        );
    }
}
