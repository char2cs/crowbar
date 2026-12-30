use crate::session::chats::row_display::Activity;
use slotview::{Action, Badge, Subtitle};

use crate::session::chats::entry::Anchoring;
use crate::session::chats::entry::Attention;
use crate::session::chats::entry::Checkout;
use crate::session::chats::entry::Mark;
use crate::session::chats::entry::Place;
use crate::session::chats::entry::RowFlow;
use crate::session::chats::entry::RowId;
use crate::session::chats::entry::RowKind;
use crate::session::chats::operation::OperationId;
use crate::session::chats::row_display::Expansion;
use crate::session::chats::row_display::Font;
use crate::session::chats::row_display::Nesting;
use crate::session::chats::row_display::Operation;
use crate::session::chats::row_display::OperationPhase;
use crate::session::chats::row_display::Presence;
use crate::session::chats::row_display::Titling;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Row {
    pub id: RowId,
    pub kind: RowKind,
    pub depth: u8,
    pub label: String,
    pub titling: Titling,
    pub activity: Activity,
    pub nesting: Nesting,
    pub presence: Presence,
    pub mark: Option<Mark>,
    pub pending_move: Option<String>,
    pub operation: Option<Operation>,
    pub subtitle: Subtitle,
    pub badges: Vec<Badge>,
    pub font: Font,
    pub greyed: bool,
    pub view: Option<String>,
    pub owner: Option<String>,
    pub owner_off: Option<String>,
    pub owned_root: bool,
    pub place: Place,
    pub path: Option<String>,
    pub actions: Vec<Action>,
    pub attention: Attention,
    pub anchoring: Anchoring,
    pub starts: Expansion,
    pub checkout: Checkout,
    pub flow: Option<RowFlow>,
}

impl Row {
    pub fn new(
        id: impl Into<RowId>,
        kind: RowKind,
        depth: u8,
        label: impl Into<String>,
    ) -> Self {
        Self {
            id: id.into(),
            kind,
            depth,
            label: label.into(),
            titling: Titling::Final,
            activity: Activity::Idle,
            nesting: Nesting::Leaf,
            presence: Presence::Absent,
            mark: None,
            pending_move: None,
            operation: None,
            subtitle: Subtitle::default(),
            badges: Vec::new(),
            font: Font::default(),
            greyed: false,
            view: None,
            owner: None,
            owner_off: None,
            owned_root: false,
            place: Place::Held,
            path: None,
            actions: Vec::new(),
            attention: Attention::default(),
            anchoring: Anchoring::default(),
            starts: Expansion::default(),
            checkout: Checkout::default(),
            flow: None,
        }
    }
}

impl Row {
    pub fn is_enterable(&self) -> bool {
        self.view.is_some() && !self.greyed
    }

    pub fn is_container(&self) -> bool {
        self.kind == RowKind::Folder
    }

    pub fn draws_as_operation(&self) -> bool {
        let own_failure = self.operation.as_ref().is_some_and(|operation| {
            matches!(operation.phase, OperationPhase::Failed { .. }) && operation.id.is_none()
        });
        self.operation.is_some() && !(self.owned_root && own_failure)
    }

    pub fn shown_label(&self) -> &str {
        match &self.operation {
            Some(operation) if self.draws_as_operation() => &operation.label,
            _ => &self.label,
        }
    }

    pub fn cancellable_operation(&self) -> Option<OperationId> {
        self.operation.as_ref()?.cancellable()
    }

    pub fn only_unfolds(&self) -> bool {
        let has_no_page = self.is_container() && self.view.is_none();
        has_no_page && self.nesting == Nesting::Parent
    }

    pub fn stays_put(&self) -> bool {
        let is_folder_drawn = self.is_container() || self.owner.is_some();
        let of_off_extension = is_folder_drawn && self.owner_off.is_some();
        self.anchoring == Anchoring::Anchored || of_off_extension
    }

    pub fn is_folder_of_off_extension(&self) -> bool {
        self.is_container() && self.owner.is_some() && self.owner_off.is_some()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Ownership = (
        &'static str,
        RowKind,
        Option<&'static str>,
        bool,
        (bool, bool),
    );

    const CASES: [Ownership; 5] = [
        (
            "an off extension's folder",
            RowKind::Folder,
            Some("git"),
            true,
            (true, true),
        ),
        (
            "its worktree's thread row",
            RowKind::Chat,
            Some("git"),
            true,
            (false, true),
        ),
        (
            "a thread inside it",
            RowKind::Chat,
            None,
            true,
            (false, false),
        ),
        (
            "a user folder inside it",
            RowKind::Folder,
            None,
            true,
            (false, true),
        ),
        (
            "its folder while on",
            RowKind::Folder,
            Some("git"),
            false,
            (false, false),
        ),
    ];

    #[test]
    fn an_off_extensions_folders_stay_put_and_only_its_own_row_is_its_folder() {
        for (name, kind, owner, off, (own, stays)) in CASES {
            let mut row = Row::new("r", kind, 0, "r");
            row.owner = owner.map(str::to_owned);
            row.owner_off = off.then(|| "Git".to_owned());
            assert_eq!(row.is_folder_of_off_extension(), own, "{name}");
            assert_eq!(row.stays_put(), stays, "{name}");
        }
    }

    fn running(id: Option<&str>) -> Operation {
        Operation {
            label: "r".into(),
            phase: OperationPhase::Running,
            id: id.map(OperationId::from),
            detail: None,
            dismissible: true,
        }
    }

    #[test]
    fn only_a_parent_folder_without_a_page_does_nothing_but_unfold() {
        let cases = [
            (
                "a parent folder",
                RowKind::Folder,
                Nesting::Parent,
                None,
                true,
            ),
            ("a leaf folder", RowKind::Folder, Nesting::Leaf, None, false),
            ("a parent chat", RowKind::Chat, Nesting::Parent, None, false),
            (
                "a folder with a page",
                RowKind::Folder,
                Nesting::Parent,
                Some("board"),
                false,
            ),
        ];
        for (name, kind, nesting, view, only) in cases {
            let mut row = Row::new("r", kind, 0, "r");
            row.nesting = nesting;
            row.view = view.map(str::to_owned);
            assert_eq!(row.only_unfolds(), only, "{name}");
        }
    }

    #[test]
    fn an_anchored_row_stays_put_whatever_its_kind() {
        for kind in [RowKind::Folder, RowKind::Chat] {
            let mut row = Row::new("r", kind, 0, "r");
            row.anchoring = Anchoring::Anchored;
            assert!(row.stays_put(), "{kind:?}");
        }
    }

    #[test]
    fn a_running_row_with_an_operation_id_names_what_to_cancel() {
        let cases = [
            ("a busy folder", RowKind::Folder, Some("op")),
            ("a busy worktree's thread row", RowKind::Chat, Some("op")),
            ("a thread being created", RowKind::Chat, None),
        ];
        for (name, kind, id) in cases {
            let mut row = Row::new("r", kind, 0, "r");
            row.operation = Some(running(id));
            let named = row.cancellable_operation();
            assert_eq!(named, id.map(OperationId::from), "{name}");
        }
    }

    fn failed(id: Option<&str>) -> Operation {
        let mut operation = running(id);
        operation.label = "feature".into();
        operation.phase = OperationPhase::Failed {
            reason: "no".into(),
        };
        operation
    }

    #[test]
    fn a_row_is_drawn_and_named_as_an_operation_unless_it_is_a_failed_repo_root() {
        let cases = [
            (None, false, false),
            (Some(running(None)), false, true),
            (Some(running(None)), true, true),
            (Some(failed(None)), false, true),
            (Some(failed(None)), true, false),
            (Some(failed(Some("action"))), true, true),
        ];
        for (operation, owned_root, drawn) in cases {
            let mut row = Row::new("r", RowKind::Folder, 1, "src");
            row.owned_root = owned_root;
            row.operation = operation;
            assert_eq!(row.draws_as_operation(), drawn);
            let named = row.operation.as_ref().filter(|_| drawn);
            let expected = named.map_or("src", |operation| operation.label.as_str());
            assert_eq!(row.shown_label(), expected);
        }
    }

    #[test]
    fn a_folder_is_enterable_only_with_a_view_and_while_its_owner_is_on() {
        let cases = [
            ("no view", None, false, false),
            ("a view", Some("run"), false, true),
            ("a view, owner off", Some("run"), true, false),
        ];
        for (name, view, greyed, enterable) in cases {
            let mut row = Row::new("f", RowKind::Folder, 0, "Release");
            row.view = view.map(str::to_owned);
            row.greyed = greyed;
            assert_eq!(row.is_enterable(), enterable, "{name}");
        }
    }
}
