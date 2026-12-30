use slotview::Hover;
use ui::IconName;

use crate::panels::chats::row_elements::row_cluster::button::action_icon;

use sidebar::{Checkout, Command, Intent, OperationPhase, Row, RowKind};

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
        let after = [Self::removal_of(row), Self::thread_of(row)];
        Hover::compose(
            before.into_iter().flatten().collect(),
            &row.actions,
            after.into_iter().flatten().collect(),
        )
    }

    pub(crate) fn removal_of(row: &Row) -> Option<Self> {
        (!row.greyed && row.owner.is_none() && matches!(row.kind, RowKind::Chat | RowKind::Folder))
            .then_some(Self::Remove)
    }

    pub(crate) fn thread_of(row: &Row) -> Option<Self> {
        let unusable = row.checkout == Checkout::Missing || is_of_off_extension(row);
        (!(row.greyed || is_failed(row) || unusable)).then_some(Self::Thread)
    }

    pub(crate) fn icon(self) -> IconName {
        match self {
            Self::RepoMenu => IconName::DotsThreeBold,
            Self::Remove => IconName::XBold,
            Self::Thread => IconName::ArrowElbowDownRightBold,
        }
    }

    pub(crate) fn tooltip(
        self,
        row: &Row,
    ) -> String {
        let name = row.shown_label();
        match self {
            Self::RepoMenu => format!("More actions for {name}"),
            Self::Remove => format!("Remove {name}"),
            Self::Thread => format!("Thread {name}"),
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

fn is_of_off_extension(row: &Row) -> bool {
    row.owner.is_some() && row.owner_off.is_some()
}

fn is_repo_menu_row(row: &Row) -> bool {
    row.owned_root
}

fn is_failed(row: &Row) -> bool {
    row.operation
        .as_ref()
        .is_some_and(|operation| matches!(operation.phase, OperationPhase::Failed { .. }))
}

pub(crate) fn owner_discards_failure(row: &Row) -> bool {
    let unnamed = row
        .operation
        .as_ref()
        .is_some_and(|operation| operation.id.is_none());
    is_failed(row) && unnamed && RowVerb::hover_items(row).iter().any(draws_x)
}

fn draws_x(item: &Hover<RowVerb>) -> bool {
    let Hover::Action(action) = item else {
        return false;
    };
    action.icon.as_deref().and_then(action_icon) == Some(IconName::XBold)
}

#[cfg(test)]
mod tests {
    use super::*;
    use sidebar::Operation;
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
        row.checkout = Checkout::Missing;
        row
    }

    fn directoryless() -> Row {
        let mut row = owned(RowKind::Folder, &[]);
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

    fn off_directoryless() -> Row {
        let mut row = directoryless();
        row.owner_off = Some("Git".into());
        row
    }

    fn off_checkout() -> Row {
        let mut row = worktree();
        row.actions = Vec::new();
        row.owner_off = Some("Git".into());
        row
    }

    fn user_chat_in_off() -> Row {
        let mut row = user_chat();
        row.owner_off = Some("Git".into());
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
            "a switched off extensions row without a directory offers nothing",
            off_directoryless,
            &[],
        ),
        ("nor does its row with a directory", off_checkout, &[]),
        (
            "a user chat inside it keeps what it had",
            user_chat_in_off,
            &["Remove", "Thread"],
        ),
        (
            "an extensions row without a directory offers a thread",
            directoryless,
            &["Thread"],
        ),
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

    #[test]
    fn an_off_owner_names_itself_in_the_tooltip() {
        assert_eq!(off_tooltip(&off_repo()).as_deref(), Some("Git is off"));
        assert_eq!(off_tooltip(&repo()), None);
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

    type Built = (fn() -> Row, bool);

    #[test]
    fn only_a_failed_row_its_owner_can_x_away_is_discarded_by_the_owner() {
        let cases: [Built; 4] = [
            (discardable, true),
            (refused_action, false),
            (failed, false),
            (worktree, false),
        ];
        for (build, expected) in cases {
            assert_eq!(owner_discards_failure(&build()), expected);
        }
    }

    #[test]
    fn a_core_verb_is_named_after_its_row() {
        let row = user_chat();
        let cases = [
            (RowVerb::RepoMenu, "More actions for hi"),
            (RowVerb::Remove, "Remove hi"),
            (RowVerb::Thread, "Thread hi"),
        ];
        for (verb, expected) in cases {
            assert_eq!(verb.tooltip(&row), expected);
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
    }
}
