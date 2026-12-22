use crate::session::chats::row_display::Activity;
use slotview::{Action, Badge, Subtitle};

use crate::session::chats::entry::Mark;
use crate::session::chats::entry::RowId;
use crate::session::chats::entry::RowKind;
use crate::session::chats::operation::OperationId;
use crate::session::chats::row_display::Font;
use crate::session::chats::row_display::Nesting;
use crate::session::chats::row_display::Operation;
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
    pub path: Option<String>,
    pub actions: Vec<Action>,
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
            path: None,
            actions: Vec::new(),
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

    pub fn cancellable_operation(&self) -> Option<OperationId> {
        let operation = self.operation.as_ref().filter(|_| self.is_container())?;
        operation.cancellable()
    }

    pub fn is_folder_under_off_extension(&self) -> bool {
        self.is_container() && self.owner_off.is_some()
    }

    pub fn is_folder_of_off_extension(&self) -> bool {
        self.owner.is_some() && self.is_folder_under_off_extension()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::chats::row_display::OperationPhase;

    type Ownership = (&'static str, RowKind, Option<&'static str>, bool, bool);

    const CASES: [Ownership; 4] = [
        (
            "an off extension's folder",
            RowKind::Folder,
            Some("git"),
            true,
            true,
        ),
        ("its thread row", RowKind::Chat, Some("git"), true, false),
        (
            "a user folder inside it",
            RowKind::Folder,
            None,
            true,
            false,
        ),
        (
            "its folder while on",
            RowKind::Folder,
            Some("git"),
            false,
            false,
        ),
    ];

    #[test]
    fn only_the_off_extensions_own_folder_row_is_its_folder() {
        for (name, kind, owner, off, expected) in CASES {
            let mut row = Row::new("r", kind, 0, "r");
            row.owner = owner.map(str::to_owned);
            row.owner_off = off.then(|| "Git".to_owned());
            assert_eq!(row.is_folder_of_off_extension(), expected, "{name}");
            let under = off && kind == RowKind::Folder;
            assert_eq!(row.is_folder_under_off_extension(), under, "{name}");
        }
    }

    #[test]
    fn only_a_busy_folder_row_names_an_operation_to_cancel() {
        let busy = Operation {
            label: "r".into(),
            phase: OperationPhase::Running,
            id: Some(OperationId::from("op")),
            detail: None,
        };
        for (kind, expected) in [(RowKind::Folder, true), (RowKind::Chat, false)] {
            let mut row = Row::new("r", kind, 0, "r");
            row.operation = Some(busy.clone());
            assert_eq!(row.cancellable_operation().is_some(), expected, "{kind:?}");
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
