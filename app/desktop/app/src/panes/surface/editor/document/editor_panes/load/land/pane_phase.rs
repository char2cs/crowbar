use gpui::Entity;

pub(crate) enum PanePhase {
    Waiting,
    Joining,
    Reading,
    Read(crate::panes::surface::editor::document::editor_panes::load::land::landed::Landed),
    Shown(Entity<editorview::EditorView>),
    Unavailable(editor::OpenFailure),
    Retrying(editor::OpenFailure),
}

impl PanePhase {
    pub(crate) const fn holds_draft(&self) -> bool {
        matches!(self, Self::Read(landed) if landed.draft.is_some())
    }

    pub(crate) fn holds_moved_draft(&self) -> bool {
        matches!(self, Self::Read(landed) if landed.draft_over_moved_disk())
    }

    pub(crate) fn says_why(&self) -> bool {
        matches!(self, Self::Unavailable(_) | Self::Retrying(_))
    }
}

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
                PanePhase::Read(crate::panes::surface::editor::document::editor_panes::load::land::landed::Landed::default()),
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
        let landed =
            crate::panes::surface::editor::document::editor_panes::load::land::landed::Landed {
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
