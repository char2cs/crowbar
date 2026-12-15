use slotview::{Badges, Tone};
use ui::IconName;

use sidebar::{Expansion, Row, RowKind};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum RowGlyph {
    Mark,
    Icon(IconName),
    Lead(IconName, Tone),
}

impl RowGlyph {
    pub(crate) fn of(
        row: &Row,
        expansion: Expansion,
    ) -> Option<Self> {
        if let Some(lead) = Self::lead(row) {
            return Some(lead);
        }
        match row.kind {
            RowKind::Folder if row.owner.is_some() && row.mark.is_some() => Some(Self::Mark),
            RowKind::Folder => Some(Self::folder(expansion)),
            RowKind::Chat => None,
        }
    }

    fn lead(row: &Row) -> Option<Self> {
        let badge = Badges::new(&row.badges).lead()?;
        let icon = match badge.icon.as_deref()? {
            "lock" => IconName::LockFill,
            "lock-open" => IconName::LockOpen,
            "warning" => IconName::Warning,
            "git-branch" => IconName::GitBranchFill,
            _ => return None,
        };
        Some(Self::Lead(icon, badge.tone))
    }

    fn folder(expansion: Expansion) -> Self {
        let name = match expansion {
            Expansion::Expanded => IconName::FolderOpenDuotone,
            Expansion::Collapsed => IconName::FolderDuotone,
        };
        Self::Icon(name)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use slotview::Badge;

    fn marked_folder() -> Row {
        let mut row = Row::new("r", RowKind::Folder, 0, "demo");
        row.owner = Some("git".into());
        row.mark = Some(sidebar::Mark::Fallback);
        row
    }

    fn folder() -> Row {
        Row::new("f", RowKind::Folder, 1, "src")
    }

    fn chat() -> Row {
        Row::new("c", RowKind::Chat, 1, "hi")
    }

    fn lead_badged() -> Row {
        let mut row = Row::new("w", RowKind::Chat, 1, "feature");
        row.badges = vec![Badge {
            icon: Some("lock".into()),
            text: None,
            tone: Tone::Warning,
            tooltip: None,
            lead: true,
            compact: false,
        }];
        row
    }

    type Case = (&'static str, fn() -> Row, Expansion, Option<RowGlyph>);

    const CASES: &[Case] = &[
        (
            "an owned folder keeps its mark",
            marked_folder,
            Expansion::Expanded,
            Some(RowGlyph::Mark),
        ),
        (
            "closed folder",
            folder,
            Expansion::Collapsed,
            Some(RowGlyph::Icon(IconName::FolderDuotone)),
        ),
        (
            "open folder",
            folder,
            Expansion::Expanded,
            Some(RowGlyph::Icon(IconName::FolderOpenDuotone)),
        ),
        ("a chat has none", chat, Expansion::Expanded, None),
        (
            "a lead badge takes the glyph slot as the lock",
            lead_badged,
            Expansion::Expanded,
            Some(RowGlyph::Lead(IconName::LockFill, Tone::Warning)),
        ),
    ];

    #[test]
    fn only_folders_and_lead_badges_have_a_glyph() {
        for (name, build, expansion, expected) in CASES {
            assert_eq!(RowGlyph::of(&build(), *expansion), *expected, "{name}");
        }
    }
}
