mod glyph_tone;

use sidebar::{Lock, Row, WorkspaceStatus, Worktree};
use ui::IconName;

pub(crate) use glyph_tone::GlyphTone;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) struct ChatGlyph {
    pub(crate) icon: IconName,
    pub(crate) tone: GlyphTone,
}

impl ChatGlyph {
    pub(crate) fn of(row: &Row) -> Self {
        if let Some(workspace) = &row.workspace {
            return Self::toned(status_icon(workspace.status));
        }
        if row.lock == Lock::Locked {
            return Self::plain(IconName::LockFill);
        }
        if row.worktree == Worktree::Owned {
            return Self::plain(IconName::GitBranchFill);
        }
        Self::plain(IconName::ChatsCircle)
    }

    fn toned((icon, tone): (IconName, GlyphTone)) -> Self {
        Self { icon, tone }
    }

    fn plain(icon: IconName) -> Self {
        Self::toned((icon, GlyphTone::Plain))
    }
}

fn status_icon(status: WorkspaceStatus) -> (IconName, GlyphTone) {
    match status {
        WorkspaceStatus::Placeholder | WorkspaceStatus::PrConflicts => {
            (IconName::WarningFill, GlyphTone::Attention)
        },
        WorkspaceStatus::Locked => (IconName::LockFill, GlyphTone::Plain),
        WorkspaceStatus::New => (IconName::GitBranchFill, GlyphTone::Plain),
        WorkspaceStatus::Deleted | WorkspaceStatus::PrClosed => {
            (IconName::GitForkFill, GlyphTone::Closed)
        },
        WorkspaceStatus::PrOpen => (IconName::GitPullRequestFill, GlyphTone::Open),
        WorkspaceStatus::PrMerged => (IconName::GitMergeFill, GlyphTone::Merged),
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Activity, RowKind, Workspace};

    use super::*;

    fn branch_in(status: WorkspaceStatus) -> Row {
        let mut row = Row::new("b", RowKind::Branch, 1, "main");
        row.workspace = Some(Workspace {
            status,
            branch: "x".into(),
            added: 0,
            deleted: 0,
            held_by_path: None,
        });
        row
    }

    #[test]
    fn a_working_chat_still_names_its_idle_glyph() {
        let mut row = branch_in(WorkspaceStatus::PrMerged);
        row.activity = Activity::Working;
        let merged = ChatGlyph {
            icon: IconName::GitMergeFill,
            tone: GlyphTone::Merged,
        };
        assert_eq!(ChatGlyph::of(&row), merged);
    }

    #[test]
    fn a_plain_chat_shows_the_bubble() {
        let row = Row::new("c", RowKind::Chat, 1, "hi");
        assert_eq!(ChatGlyph::of(&row).icon, IconName::ChatsCircle);
    }

    #[test]
    fn every_status_has_the_spec_glyph() {
        use GlyphTone::{Attention, Closed, Merged, Open, Plain};
        use WorkspaceStatus as Status;
        let cases = [
            (Status::Placeholder, IconName::WarningFill, Attention),
            (Status::Locked, IconName::LockFill, Plain),
            (Status::New, IconName::GitBranchFill, Plain),
            (Status::PrConflicts, IconName::WarningFill, Attention),
            (Status::Deleted, IconName::GitForkFill, Closed),
            (Status::PrClosed, IconName::GitForkFill, Closed),
            (Status::PrOpen, IconName::GitPullRequestFill, Open),
            (Status::PrMerged, IconName::GitMergeFill, Merged),
        ];
        for (status, icon, tone) in cases {
            let row = branch_in(status);
            let want = ChatGlyph::toned((icon, tone));
            assert_eq!(ChatGlyph::of(&row), want, "{status:?}");
        }
    }
}
