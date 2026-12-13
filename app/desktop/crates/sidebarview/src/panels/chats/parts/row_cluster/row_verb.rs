use slotview::Hover;
use ui::IconName;

use sidebar::{Command, Intent, Lock, OperationPhase, Row, RowKind, WorkspaceStatus};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum RowVerb {
    RepoMenu,
    Remove,
    Thread,
}

impl RowVerb {
    pub(crate) fn hover_items(row: &Row) -> Vec<Hover<Self>> {
        if row.greyed {
            return Vec::new();
        }
        let before = [is_repo_menu_row(row).then_some(Self::RepoMenu)];
        let after = [
            is_removable(row).then_some(Self::Remove),
            is_threadable(row).then_some(Self::Thread),
        ];
        Hover::compose(
            before.into_iter().flatten().collect(),
            &row.actions,
            after.into_iter().flatten().collect(),
        )
    }

    pub(crate) fn icon(self) -> IconName {
        match self {
            Self::RepoMenu => IconName::DotsThreeBold,
            Self::Remove => IconName::XBold,
            Self::Thread => IconName::ArrowElbowDownRightBold,
        }
    }

    pub(crate) fn intent(
        self,
        row: &Row,
    ) -> Option<Intent> {
        let id = row.id.clone();
        match self {
            Self::RepoMenu => None,
            Self::Remove => Some(Intent::RequestRemoval(id)),
            Self::Thread => Some(Intent::Send(Command::Thread(id))),
        }
    }
}

pub(crate) fn off_tooltip(row: &Row) -> Option<String> {
    row.owner_off
        .as_ref()
        .map(|extension| format!("{extension} is off"))
}

fn is_repo_menu_row(row: &Row) -> bool {
    row.owned_root || row.kind == RowKind::RepoHeader
}

fn is_failed(row: &Row) -> bool {
    row.operation
        .as_ref()
        .is_some_and(|operation| matches!(operation.phase, OperationPhase::Failed { .. }))
}

fn is_pathless(row: &Row) -> bool {
    row.owner.is_some() && row.path.is_none()
}

fn is_held_placeholder(row: &Row) -> bool {
    row.workspace.as_ref().is_some_and(|workspace| {
        workspace.held_by_path.is_some() || workspace.status == WorkspaceStatus::Placeholder
    })
}

fn is_threadable(row: &Row) -> bool {
    !(is_failed(row) || is_pathless(row) || is_held_placeholder(row))
}

fn is_removable(row: &Row) -> bool {
    let core_owned = row.owner.is_none() && row.lock == Lock::Unlocked;
    core_owned && matches!(row.kind, RowKind::Chat | RowKind::Folder)
}

#[cfg(test)]
mod tests {
    use super::*;
    use sidebar::{Operation, Workspace};
    use slotview::Action;

    const MANIFEST: &str = r#"[
        {"id":"git.detach","placement":"hover","on":"stated","label":"Detach"},
        {"id":"git.retry","placement":"hover","on":"stated","label":"Retry"},
        {"id":"git.discard","placement":"hover","on":"stated","label":"Discard"},
        {"id":"git.import","placement":"hover","on":"owned","label":"Import"},
        {"id":"git.lock","placement":"menu","on":"stated","label":"Lock"}
    ]"#;

    fn shown(ids: &[&str]) -> Vec<Action> {
        Action::read_all(MANIFEST)
            .unwrap_or_default()
            .into_iter()
            .filter(|action| ids.contains(&action.id.as_str()))
            .map(|action| action.of_extension("git", "Git"))
            .collect()
    }

    fn owned(
        kind: RowKind,
        ids: &[&str],
    ) -> Row {
        let mut row = Row::new("r", kind, 1, "feature");
        row.owner = Some("git".into());
        row.path = Some("/w/feature".into());
        row.actions = shown(ids);
        row
    }

    fn worktree() -> Row {
        owned(RowKind::Chat, &["git.discard"])
    }

    fn held() -> Row {
        let mut row = owned(RowKind::Chat, &["git.detach", "git.discard"]);
        row.path = None;
        row
    }

    fn failed() -> Row {
        let mut row = owned(RowKind::Folder, &["git.retry"]);
        row.operation = Some(Operation {
            label: "feature".into(),
            phase: refused(),
        });
        row
    }

    fn refused() -> OperationPhase {
        OperationPhase::Failed {
            reason: "no".into(),
        }
    }

    fn repo() -> Row {
        let mut row = owned(RowKind::Folder, &["git.import"]);
        row.owned_root = true;
        row
    }

    fn failed_repo() -> Row {
        let mut row = failed();
        row.owned_root = true;
        row
    }

    fn user_chat() -> Row {
        Row::new("c", RowKind::Chat, 2, "hi")
    }

    fn user_folder() -> Row {
        Row::new("f", RowKind::Folder, 1, "src")
    }

    fn off_repo() -> Row {
        let mut row = repo();
        row.greyed = true;
        row.owner_off = Some("Git".into());
        row
    }

    fn held_by_checkout() -> Row {
        let mut row = Row::new("b", RowKind::Branch, 1, "feature");
        row.workspace = Some(Workspace {
            status: WorkspaceStatus::New,
            branch: "feature".into(),
            added: 0,
            deleted: 0,
            held_by_path: Some("/tmp/x".into()),
        });
        row
    }

    fn placed(row: &Row) -> Vec<String> {
        RowVerb::hover_items(row).into_iter().map(named).collect()
    }

    fn named(item: Hover<RowVerb>) -> String {
        match item {
            Hover::Core(verb) => format!("{verb:?}"),
            Hover::Action(action) => action.id,
        }
    }

    type Case = (&'static str, fn() -> Row, &'static [&'static str]);

    const CASES: &[Case] = &[
        (
            "a chat can be removed and threaded by core",
            user_chat,
            &["Remove", "Thread"],
        ),
        (
            "a user folder can be removed and threaded by core",
            user_folder,
            &["Remove", "Thread"],
        ),
        (
            "a worktree row has no menu: git's discard goes before the thread",
            worktree,
            &["git.discard", "Thread"],
        ),
        (
            "a held row: detach then discard, no thread",
            held,
            &["git.detach", "git.discard"],
        ),
        ("a failed row: retry and no thread", failed, &["git.retry"]),
        (
            "a repo row: menu, import, thread",
            repo,
            &["RepoMenu", "git.import", "Thread"],
        ),
        (
            "a failed repo row keeps its menu",
            failed_repo,
            &["RepoMenu", "git.retry"],
        ),
        (
            "a greyed enterable folder shows no hover items",
            off_repo,
            &[],
        ),
        (
            "legacy held branch rows draw no thread and no core remove",
            held_by_checkout,
            &[],
        ),
    ];

    #[test]
    fn hover_items_follow_the_row() {
        for (name, build, expected) in CASES {
            assert_eq!(placed(&build()), *expected, "{name}");
        }
    }

    #[test]
    fn an_off_owner_names_itself_in_the_tooltip() {
        assert_eq!(off_tooltip(&off_repo()).as_deref(), Some("Git is off"));
        assert_eq!(off_tooltip(&repo()), None);
    }

    #[test]
    fn core_verbs_act_on_the_row() {
        let row = user_chat();
        assert_eq!(RowVerb::RepoMenu.intent(&row), None, "repo menu is a popup");
        assert_eq!(
            RowVerb::Remove.intent(&row),
            Some(Intent::RequestRemoval(row.id.clone()))
        );
        assert_eq!(
            RowVerb::Thread.intent(&row),
            Some(Intent::Send(Command::Thread(row.id.clone())))
        );
    }
}
