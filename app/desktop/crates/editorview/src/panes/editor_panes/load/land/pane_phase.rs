use gpui::Entity;

pub enum PanePhase {
    Waiting,
    Joining,
    Reading,
    Read(crate::panes::editor_panes::load::land::landed::Landed),
    Shown(Entity<crate::EditorView>),
    Unavailable(editor::OpenFailure),
    Retrying(editor::OpenFailure),
}

impl PanePhase {
    pub const fn holds_draft(&self) -> bool {
        matches!(self, Self::Read(landed) if landed.draft.is_some())
    }

    pub fn holds_moved_draft(&self) -> bool {
        matches!(self, Self::Read(landed) if landed.draft_over_moved_disk())
    }

    pub fn is_unread(&self) -> bool {
        matches!(self, Self::Waiting | Self::Joining | Self::Reading)
    }

    pub fn has_text(&self) -> bool {
        matches!(self, Self::Read(_) | Self::Shown(_))
    }

    pub fn says_why(&self) -> bool {
        matches!(self, Self::Unavailable(_) | Self::Retrying(_))
    }
}

ui::opaque_debug!(PanePhase);

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_pane_whose_file_could_not_be_read_says_why() {
        let gone = || editor::OpenFailure::of("a.ts", 404, None);
        let cases = [
            (PanePhase::Waiting, false),
            (PanePhase::Reading, false),
            (
                PanePhase::Read(crate::panes::editor_panes::load::land::landed::Landed::default()),
                false,
            ),
            (PanePhase::Unavailable(gone()), true),
            (PanePhase::Retrying(gone()), true),
        ];
        for (phase, expected) in cases {
            assert_eq!(phase.says_why(), expected);
        }
    }

    fn read_with(draft: Option<editor::Draft>) -> PanePhase {
        let landed = crate::panes::editor_panes::load::land::landed::Landed {
            disk: None,
            version: None,
            draft,
            sealed: false,
        };
        PanePhase::Read(landed)
    }

    #[test]
    fn only_a_read_not_yet_shown_holds_a_draft() {
        let typed = editor::Draft {
            uri: "crowbar-workspace://w1/a.ts".to_owned(),
            text: "typed".to_owned(),
            saved_text: String::new(),
            detached: false,
            version: None,
            sent: editor::SentTexts::default(),
        };
        let cases = [
            (read_with(Some(typed)), true),
            (read_with(None), false),
            (PanePhase::Waiting, false),
        ];
        for (phase, expected) in cases {
            assert_eq!(phase.holds_draft(), expected);
        }
    }
}
