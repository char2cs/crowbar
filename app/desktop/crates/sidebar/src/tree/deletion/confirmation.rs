use crate::shell::Command;
use crate::tree::deletion::hold::Hold;
use crate::tree::deletion::removal_kind::RemovalKind;
use crate::tree::deletion::removal_target::RemovalTarget;

const SPACE_LEAD: &str = "Everything inside it will be deleted.";
const REPO_LEAD: &str = "All workspaces in this repository will be deleted. Every worktree Crowbar created for them is removed from disk. The folder you originally imported is left where it is.";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Confirmation {
    pub target: RemovalTarget,
    pub(crate) kind: RemovalKind,
    pub(crate) label: String,
}

impl Confirmation {
    pub(crate) fn for_hold(hold: &Hold) -> Self {
        Self {
            target: RemovalTarget::Row(hold.row.clone()),
            kind: hold.kind,
            label: hold.label.clone(),
        }
    }

    pub fn title(&self) -> String {
        format!("Delete {} “{}”?", self.kind.noun(), self.label)
    }

    pub fn lead(&self) -> &'static str {
        match self.kind {
            RemovalKind::Project => SPACE_LEAD,
            _ => REPO_LEAD,
        }
    }

    pub fn command(&self) -> Command {
        match &self.target {
            RemovalTarget::Project(project) => Command::DeleteProject(project.clone()),
            RemovalTarget::Row(row) => Command::CommitRemoval(row.clone()),
        }
    }

    pub fn confirm_label(&self) -> String {
        format!("Delete {}", self.kind.noun())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::ProjectId;
    use crate::shell::RowId;

    fn repo() -> Confirmation {
        Confirmation {
            target: RemovalTarget::Row(RowId::from("r")),
            kind: RemovalKind::Repo,
            label: "demo".into(),
        }
    }

    fn space() -> Confirmation {
        let mut confirmation = repo();
        confirmation.kind = RemovalKind::Project;
        confirmation.target = RemovalTarget::Project(ProjectId::from("p"));
        confirmation
    }

    type Case = (&'static str, fn() -> Confirmation, [&'static str; 3]);

    const CASES: &[Case] = &[
        (
            "a repository names the cascade",
            repo,
            [
                "Delete repository “demo”?",
                "Delete repository",
                "All workspaces",
            ],
        ),
        (
            "a space says everything inside goes",
            space,
            [
                "Delete space “demo”?",
                "Delete space",
                "Everything inside it will be deleted.",
            ],
        ),
    ];

    #[test]
    fn a_confirmation_sends_the_command_of_its_target() {
        let cases = [
            (repo(), Command::CommitRemoval(RowId::from("r"))),
            (space(), Command::DeleteProject(ProjectId::from("p"))),
        ];
        for (confirmation, command) in cases {
            assert_eq!(confirmation.command(), command, "{}", confirmation.title());
        }
    }

    #[test]
    fn the_questions_name_the_noun_and_the_cascade() {
        for (name, build, [title, button, lead]) in CASES {
            let confirmation = build();
            assert_eq!(confirmation.title(), *title, "{name}: title");
            assert_eq!(confirmation.confirm_label(), *button, "{name}: button");
            assert!(confirmation.lead().starts_with(lead), "{name}: lead");
        }
    }
}
