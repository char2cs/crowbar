mod failure;
mod tooltip;

pub use failure::owner_discards_failure;
pub use tooltip::off_tooltip;

use slotview::Hover;

use crate::session::{Command, Intent, Row, RowKind};
use crate::view::menu::row_verb::failure::is_failed;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum RowVerb {
    RepoMenu,
    Remove,
    Thread,
    Retry,
    Dismiss,
}

impl RowVerb {
    pub fn hover_items(row: &Row) -> Vec<Hover<Self>> {
        if row.greyed {
            return Vec::new();
        }
        let before = [is_repo_menu_row(row).then_some(Self::RepoMenu)];
        let after = [Self::removal_of(row), Self::thread_of(row)];
        Hover::compose(
            before.into_iter().flatten().collect(),
            &row.actions,
            after.into_iter().flatten().collect(),
        )
    }

    pub fn offered(row: &Row) -> Vec<Hover<Self>> {
        if !row.draws_as_operation() {
            return Self::hover_items(row);
        }
        if !is_failed(row) {
            return Vec::new();
        }
        let retry = Self::retry_of(row);
        let own = Self::hover_items(row)
            .into_iter()
            .filter(|item| retry.is_none() && matches!(item, Hover::Action(_)));
        let dismiss = Self::dismissal_of(row).map(Hover::Core);
        let retry = retry.map(Hover::Core);
        retry.into_iter().chain(own).chain(dismiss).collect()
    }

    pub fn retry_of(row: &Row) -> Option<Self> {
        let operation = row.operation.as_ref().filter(|_| is_failed(row))?;
        operation.id.as_ref().map(|_| Self::Retry)
    }

    pub fn dismissal_of(row: &Row) -> Option<Self> {
        let operation = row.operation.as_ref().filter(|_| is_failed(row))?;
        (operation.dismissible && !owner_discards_failure(row)).then_some(Self::Dismiss)
    }

    pub fn removal_of(row: &Row) -> Option<Self> {
        (!row.greyed && row.owner.is_none() && matches!(row.kind, RowKind::Chat | RowKind::Folder))
            .then_some(Self::Remove)
    }

    pub fn thread_of(row: &Row) -> Option<Self> {
        (!(row.greyed || is_failed(row) || is_pathless(row))).then_some(Self::Thread)
    }

    pub(super) fn icon(self) -> &'static str {
        match self {
            Self::RepoMenu => "dots-three",
            Self::Remove => "trash",
            Self::Thread => "chats-circle",
            Self::Retry => "arrow-clockwise",
            Self::Dismiss => "x",
        }
    }

    pub fn intent(
        self,
        row: &Row,
    ) -> Option<Intent> {
        let id = row.id.clone();
        match self {
            Self::RepoMenu => None,
            Self::Remove => Some(Intent::RequestRemoval(id)),
            Self::Thread => Some(Intent::Send(Command::Thread(id))),
            Self::Dismiss => Some(Intent::Send(Command::Dismiss(id))),
            Self::Retry => {
                let operation = row.operation.as_ref()?.id.clone()?;
                Some(Intent::Send(Command::RetryOperation(operation)))
            },
        }
    }
}

fn is_repo_menu_row(row: &Row) -> bool {
    row.owned_root
}

fn is_pathless(row: &Row) -> bool {
    row.owner.is_some() && row.path.is_none()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::{Operation, OperationPhase};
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
            id: None,
            detail: None,
            dismissible: true,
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
    ];

    #[test]
    fn hover_items_follow_the_row() {
        for (name, build, expected) in CASES {
            assert_eq!(placed(&build()), *expected, "{name}");
        }
    }

    fn discardable() -> Row {
        let mut row = failed();
        row.actions = shown(&["git.retry", "git.discard"]);
        for action in &mut row.actions {
            action.icon = (action.id == "git.discard").then(|| "x".to_owned());
        }
        row
    }

    fn refused_action() -> Row {
        let mut row = discardable();
        if let Some(operation) = row.operation.as_mut() {
            operation.id = Some("op".into());
        }
        row
    }

    fn refused_folder() -> Row {
        let mut row = refused_action();
        row.operation
            .iter_mut()
            .for_each(|held| held.dismissible = false);
        row
    }

    fn busy() -> Row {
        let mut row = refused_action();
        row.operation
            .iter_mut()
            .for_each(|held| held.phase = OperationPhase::Running);
        row
    }

    const OFFERED: &[Case] = &[
        (
            "a row at rest: what hovers",
            worktree,
            &["git.discard", "Thread"],
        ),
        (
            "its owner can retry, it is dismissed",
            failed,
            &["git.retry", "Dismiss"],
        ),
        (
            "its owner discards it: no second way",
            discardable,
            &["git.retry", "git.discard"],
        ),
        (
            "a named operation is run again",
            refused_action,
            &["Retry", "Dismiss"],
        ),
        ("one that stays", refused_folder, &["Retry"]),
        ("one that runs", busy, &[]),
        (
            "a failed repository is drawn as a row",
            failed_repo,
            &["RepoMenu", "git.retry"],
        ),
    ];

    #[test]
    fn a_failed_row_offers_what_its_failure_line_draws() {
        for (name, build, expected) in OFFERED {
            let offered = RowVerb::offered(&build()).into_iter().map(named);
            assert_eq!(offered.collect::<Vec<_>>(), *expected, "{name}");
        }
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
        assert_eq!(RowVerb::Retry.intent(&row), None, "nothing failed");
        assert_eq!(
            RowVerb::Retry.intent(&refused_action()),
            Some(Intent::Send(Command::RetryOperation("op".into())))
        );
        assert_eq!(
            RowVerb::Dismiss.intent(&row),
            Some(Intent::Send(Command::Dismiss(row.id.clone())))
        );
    }
}
