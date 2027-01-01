use gpui::FontWeight;
use slotview::Badges;

use crate::look::Look;
use crate::look::face::{DETAIL, DETAIL_LINE, Face, GLYPH, MONO_DETAIL, NAME_LINE, SPINNER};

const SHELL_GAP: f32 = 12.0;
const MOST_LINES: f32 = 2.0;

impl Face<'_> {
    pub(crate) fn height(
        &self,
        look: &Look,
        room: f32,
        usual: f32,
    ) -> f32 {
        if !look.is_huge() {
            return usual;
        }
        let room = room - self.beside_the_words(look);
        let name = gpui::Font {
            weight: FontWeight::MEDIUM,
            ..gpui::font(self.family(look).0)
        };
        let label = self.row.shown_label();
        let names = look.lines_of(label, name, (self.family(look).1, room));
        let details = self.detail_lines(look, room);
        let words = names
            .min(MOST_LINES)
            .mul_add(NAME_LINE, details * DETAIL_LINE);
        usual.max(words + usual - NAME_LINE - DETAIL_LINE)
    }

    fn beside_the_words(
        &self,
        look: &Look,
    ) -> f32 {
        let pictured = |size: f32| f32::from(look.picture(size)) + SHELL_GAP;
        let glyph = self.glyph(look).map(|_| pictured(GLYPH));
        let spinner = self.is_busy().then(|| pictured(SPINNER));
        let mono = gpui::font(look.mono);
        let badges = Badges::new(&self.row.badges);
        let texts = badges.trailing().filter_map(|badge| badge.text.clone());
        let wide = |text: String| look.width(&text, mono.clone(), MONO_DETAIL) + SHELL_GAP;
        let badged: f32 = texts.map(wide).sum();
        glyph.unwrap_or_default() + spinner.unwrap_or_default() + badged
    }

    fn detail_lines(
        &self,
        look: &Look,
        room: f32,
    ) -> f32 {
        if let Some(sentence) = self.sentence() {
            let lines = look.lines(&sentence, (DETAIL, room));
            return lines.min(MOST_LINES);
        }
        let is_bare = self.place.is_none() && self.row.subtitle.is_empty();
        f32::from(u8::from(!is_bare))
    }
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use gpui::{TestAppContext, px};
    use sidebar::Attention;
    use ui::{Motion, Rotation};

    use super::*;
    use crate::look::turns::Turns;
    use crate::test_support::rows::thread;

    const USUAL: f32 = 54.0;

    #[gpui::test]
    fn a_face_takes_the_room_its_lines_need_at_an_accessibility_size(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let cx = cx.add_empty_window();
        let short = thread("a", 0, "Sync");
        let mut long = thread("b", 0, "Open the gate of the old lighthouse by the harbour");
        long.attention = Attention::Needed;
        for (row, scale, is_higher) in [
            (&short, 3.0, false),
            (&long, 1.0, false),
            (&long, 3.0, true),
        ] {
            cx.update(|window, _| window.set_rem_size(px(16.0 * scale)));
            let now = Instant::now();
            let turns = Turns::new(Rotation::new(now), now, Motion::default());
            let look = cx.update(|window, cx| Look::of(window, cx, turns));
            let high = Face::of(row).height(&look, 300.0, USUAL);
            assert_eq!(high > USUAL, is_higher, "{scale}: {high}");
        }
    }
}
