use crate::session::chats::row_display::Activity;
use slotview::{Action, Badge, Subtitle};

use crate::session::chats::entry::Mark;
use crate::session::chats::entry::RowId;
use crate::session::chats::entry::RowKind;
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
}

#[cfg(test)]
mod tests {
    use super::*;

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
