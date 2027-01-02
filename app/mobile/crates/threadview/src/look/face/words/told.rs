use sheet::{RunningFont, RunningPart, RunningRow, RunningText, RunningTone};
use sidebar::{Font, Titling};
use slotview::Badges;

use crate::look::Look;
use crate::look::face::words::parts::{said, small, tile};
use crate::look::face::{
    DETAIL, DETAIL_LINE, Face, GAP, MONO_DETAIL, MONO_NAME, NAME, NAME_LINE, SPINNER,
};
use crate::look::turns::Turns;
use crate::view::draw::rowset::tall::GAP as ROW_GAP;

impl Face<'_> {
    pub(crate) fn told_sizes(look: &Look) -> RunningText {
        let grown = |size: f32| size * look.scale;
        RunningText {
            scale: look.scale,
            huge: look.is_huge(),
            name: grown(NAME),
            mono_name: grown(MONO_NAME),
            name_line: grown(NAME_LINE),
            detail: grown(DETAIL),
            mono_detail: grown(MONO_DETAIL),
            detail_line: grown(DETAIL_LINE),
            spinner: f32::from(look.picture(SPINNER)),
            gap: ROW_GAP,
            parts_gap: grown(GAP),
        }
    }

    pub(crate) fn told(
        &self,
        id: String,
        turns: &Turns,
    ) -> RunningRow {
        let tile = self.lead().map(tile);
        RunningRow {
            id,
            tile,
            name: self.told_name(),
            detail: self.told_detail(turns),
            badges: self.told_badges(),
            dots: self.turns().then(|| self.dots().to_owned()),
            words: self.words(),
        }
    }

    fn told_name(&self) -> RunningPart {
        let font = match (self.row.titling, self.row.font) {
            (Titling::Provisional, _) => RunningFont::Provisional,
            (_, Font::Heading) => RunningFont::Heading,
            (_, Font::Mono) => RunningFont::Mono,
            (_, Font::Text) => RunningFont::Text,
        };
        RunningPart {
            text: self.row.shown_label().to_owned(),
            tone: RunningTone::Neutral,
            font,
        }
    }

    fn told_detail(
        &self,
        turns: &Turns,
    ) -> Vec<RunningPart> {
        if let Some(text) = self.sentence() {
            return vec![said(text, RunningTone::Muted)];
        }
        let line = self.row.subtitle.line(turns.line_of(&self.row.subtitle));
        let parts = line.unwrap_or_default().iter();
        parts
            .map(|part| small(part.text.clone(), part.tone))
            .collect()
    }

    fn told_badges(&self) -> Vec<RunningPart> {
        let badges = Badges::new(&self.row.badges);
        let texts = badges
            .trailing()
            .filter_map(|badge| Some(small(badge.text.clone()?, badge.tone)));
        texts.collect()
    }
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use sidebar::Row;
    use slotview::{Badge, Tone};
    use ui::{FlickerSpinner, IconName, Motion, Rotation};

    use super::*;
    use crate::test_support::rows::{subtitle, thread, waiting, working};

    fn row_told(row: &Row) -> RunningRow {
        let start = Instant::now();
        let swapped = start + Rotation::SWAP_EVERY;
        let turns = Turns::new(Rotation::new(start), swapped, Motion::default());
        Face::of(row).told("row home a".to_owned(), &turns)
    }

    fn badge(json: &str) -> Badge {
        serde_json::from_str(json).expect("a badge")
    }

    #[test]
    fn a_row_is_told_in_the_parts_it_is_drawn_with() {
        let mut row = thread("a", 0, "Sync");
        row.subtitle = subtitle(&["tide-work", "2 changes"]);
        row.badges = vec![
            badge(r#"{"icon":"robot","tone":"accent","lead":true,"compact":false}"#),
            badge(r#"{"text":"3","tone":"positive","lead":false,"compact":false}"#),
        ];
        row.titling = Titling::Provisional;
        let row = working(vec![row], &["a"]).remove(0);
        let told = row_told(&row);
        assert_eq!(told.name.font, RunningFont::Provisional);
        assert_eq!(told.tile, Some(tile((IconName::Robot, Tone::Accent))));
        let detail: Vec<_> = told.detail.iter().map(|part| part.text.as_str()).collect();
        assert_eq!(detail, ["2 changes"], "the line that is shown now");
        assert_eq!(told.badges, [small("3".to_owned(), Tone::Positive)]);
        assert_eq!(told.dots.as_deref(), Some(FlickerSpinner::pattern_for("a")));
        assert_eq!(told.words.as_deref(), Some("Working, tide-work, 2 changes"));
    }

    #[test]
    fn a_thread_that_waits_says_so_quietly_and_does_not_turn() {
        let idle = || vec![thread("a", 0, "Sync")];
        let cases = [
            waiting(idle(), &["a"]),
            waiting(working(idle(), &["a"]), &["a"]),
        ];
        for rows in cases {
            let told = row_told(&rows[0]);
            assert_eq!(told.detail.len(), 1);
            assert_eq!(told.detail[0].text, "Waiting for you");
            assert_eq!(told.detail[0].tone, RunningTone::Muted);
            assert_eq!(told.dots, None, "{:?}", rows[0].activity);
        }
    }
}
