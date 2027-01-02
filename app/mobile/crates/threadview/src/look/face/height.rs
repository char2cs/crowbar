use crate::look::Look;
use crate::look::face::fit::Fit;
use crate::look::face::seat::Seat;
use crate::look::face::{DETAIL, DETAIL_LINE, Face, NAME_LINE};

const MOST_LINES: f32 = 2.0;

impl Face<'_> {
    pub(crate) fn height(
        &self,
        look: &Look,
        seat: Seat,
        usual: f32,
    ) -> f32 {
        if !look.is_huge() {
            return usual;
        }
        let fit = self.fit(look, seat);
        let label = self.row.shown_label();
        let size = self.family(look).1 * fit.share;
        let names = look.lines_of(label, self.name_font(look), (size, fit.name));
        let below = self.below(look, &fit);
        let words = names.min(MOST_LINES).mul_add(NAME_LINE * fit.share, below);
        usual.max(words + usual - NAME_LINE - DETAIL_LINE)
    }

    pub(super) fn below(
        &self,
        look: &Look,
        fit: &Fit,
    ) -> f32 {
        let text = self.detail_lines(look, fit.detail) * DETAIL_LINE;
        fit.below(text, look.scale)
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
        let seat = Seat {
            room: 300.0,
            end: 0.0,
        };
        for (row, scale, is_higher) in [
            (&short, 3.0, false),
            (&long, 1.0, false),
            (&long, 3.0, true),
        ] {
            cx.update(|window, _| window.set_rem_size(px(16.0 * scale)));
            let now = Instant::now();
            let turns = Turns::new(Rotation::new(now), now, Motion::default());
            let look = cx.update(|window, cx| Look::of(window, cx, turns));
            let high = Face::of(row).height(&look, seat, USUAL);
            assert_eq!(high > USUAL, is_higher, "{scale}: {high}");
        }
    }
}
