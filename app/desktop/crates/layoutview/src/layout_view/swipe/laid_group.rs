use layout::{IdeFrame, PaneGroup, Presentation, Rect, ViewMode};

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct LaidGroup {
    pub(crate) shown: Presentation,
    pub(crate) chat_clip: Option<Rect>,
    pub(crate) chat_opacity: f32,
    pub(crate) leaving: Option<Rect>,
    pub(crate) page_card: Option<Rect>,
}

impl LaidGroup {
    pub(crate) fn resting(shown: Presentation) -> Self {
        Self {
            shown,
            chat_clip: shown.chat,
            chat_opacity: 1.0,
            leaving: None,
            page_card: shown.card,
        }
    }

    pub(crate) fn editor_seen(&self) -> Option<Rect> {
        let editor = self.shown.editor?;
        let card = self
            .shown
            .card
            .filter(|_| self.page_card != self.shown.card);
        Some(card.map_or(editor, |card| editor.overlap(card)))
    }

    pub(crate) fn moving(
        group: &PaneGroup,
        frame: IdeFrame,
        leaving: Option<Rect>,
    ) -> Self {
        let (tab_bar, editor) = frame.card_rows();
        let chat = group.chat().map(|_| frame.chat_page());
        let clip = frame.chat_shown.uncovered_by(frame.card);
        let clip = leaving.map_or(clip, |gone| clip.uncovered_by(gone));
        let shown = Presentation {
            mode: ViewMode::Cover,
            chat_header: None,
            tab_bar: Some(tab_bar),
            chat,
            sash: None,
            editor: Some(editor),
            card: Some(frame.card),
        };
        Self {
            shown,
            chat_clip: chat.map(|_| clip),
            chat_opacity: frame.chat_opacity,
            leaving,
            page_card: Some(frame.page_card()),
        }
    }
}

#[cfg(test)]
mod tests {
    use layout::{Edge, IdeStop};

    use super::*;
    use crate::test_support::{layout_of, pane_id};

    #[test]
    fn nothing_of_the_chat_shows_under_the_card_or_the_one_leaving() {
        let layout = layout_of("a", &[]);
        let group = layout
            .showing("")
            .and_then(|tab| tab.group_of(&pane_id("a")));
        let area = Rect {
            x: 0.0,
            y: 0.0,
            width: 1001.0,
            height: 701.0,
        };
        let [closed, docked] = [IdeStop::Closed, IdeStop::Dock]
            .map(|stop| IdeFrame::of(stop(Edge::Right), Edge::Right, area, 0.45));
        let frame = closed.mix(&docked, 0.37);
        let gone = Rect {
            width: 100.0,
            ..docked.card
        };
        let cases = [(None, frame.card.x), (Some(gone), gone.x)];
        for (leaving, edge) in cases {
            let laid = LaidGroup::moving(group.expect("a group"), frame, leaving);
            let card = laid.shown.card.expect("a card");
            assert_eq!(card, frame.card, "where the frame puts it");
            let chat = laid.chat_clip.expect("a chat");
            assert!(chat.x + chat.width <= edge, "{chat:?} under {edge}");
        }
    }
}
