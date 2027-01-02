use gpui::{AnyElement, InteractiveElement, IntoElement, ParentElement, Styled, div, font};
use slotview::Badges;
use ui::FlickerSpinner;

use crate::look::Look;
use crate::look::face::fit::SHELL_GAP;
use crate::look::face::{Face, MONO_DETAIL, SPINNER};

impl Face<'_> {
    pub(super) fn marks(
        &self,
        look: &Look,
        end: Option<AnyElement>,
    ) -> Vec<AnyElement> {
        let badges = Badges::new(&self.row.badges);
        let texts = badges
            .trailing()
            .filter_map(|badge| Some((badge.text.clone()?, badge.tone)));
        let drawn = texts.map(|(text, tone)| {
            let called = text.clone();
            div()
                .debug_selector(move || format!("mark {called}"))
                .flex_none()
                .font_family(look.mono)
                .text_size(Look::size(MONO_DETAIL))
                .text_color(look.tone(tone))
                .child(text)
                .into_any_element()
        });
        let spinner = self.is_busy().then(|| {
            FlickerSpinner::new(format!("spin-{}", self.row.id.as_str()))
                .pattern(self.dots())
                .size(look.picture(SPINNER))
                .into_any_element()
        });
        drawn.chain(spinner).chain(end).collect()
    }

    pub(super) fn widths(
        &self,
        look: &Look,
        end: f32,
    ) -> Vec<f32> {
        let mono = font(look.mono);
        let badges = Badges::new(&self.row.badges);
        let texts = badges.trailing().filter_map(|badge| badge.text.clone());
        let texts = texts.map(|text| look.width(&text, mono.clone(), MONO_DETAIL));
        let spinner = self.is_busy().then(|| look.picture(SPINNER).into());
        let end = (end > 0.0).then_some(end - SHELL_GAP);
        texts.chain(spinner).chain(end).collect()
    }
}

pub(super) fn whole(widths: &[f32]) -> f32 {
    widths.iter().map(|width| width + SHELL_GAP).sum()
}

pub(super) fn packed(
    widths: Vec<f32>,
    room: f32,
) -> Vec<usize> {
    let mut rows: Vec<(usize, f32)> = Vec::new();
    for width in widths {
        let last = rows.last().copied().unwrap_or_default();
        let goes_on = last.0 > 0 && last.1 + width <= room;
        let (count, taken) = goes_on.then(|| rows.pop()).flatten().unwrap_or_default();
        rows.push((count + 1, taken + width + SHELL_GAP));
    }
    rows.into_iter().map(|(count, _)| count).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn marks_go_on_in_the_next_row_when_one_is_full() {
        let cases: [(f32, &[usize]); 4] = [
            (200.0, &[3]),
            (130.0, &[2, 1]),
            (60.0, &[1, 1, 1]),
            (10.0, &[1, 1, 1]),
        ];
        let marks = [50.0, 60.0, 50.0];
        for (room, wanted) in cases {
            assert_eq!(packed(marks.to_vec(), room), wanted, "{room}");
        }
        assert!((whole(&[50.0, 60.0]) - 134.0).abs() < f32::EPSILON);
    }
}
