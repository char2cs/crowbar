use std::time::Instant;

use gpui::{Div, ParentElement, Pixels, Styled, div};
use ui::{Motion, Palette};

use crate::{Item, Rotation, Segment};

#[derive(Clone, Debug, Default, Eq, PartialEq)]
pub struct Subtitle {
    lines: Vec<Vec<Segment>>,
}

impl Subtitle {
    pub fn from_items(items: &[Item]) -> Self {
        let lines = items
            .iter()
            .filter_map(|item| match item {
                Item::Subtitle { segments, .. } => Some(segments.clone()),
                Item::Badge(_) => None,
            })
            .collect();
        Self { lines }
    }

    pub fn len(&self) -> usize {
        self.lines.len()
    }

    pub fn is_empty(&self) -> bool {
        self.lines.is_empty()
    }

    pub fn is_rotating(&self) -> bool {
        self.lines.len() > 1
    }

    pub fn line(
        &self,
        index: usize,
    ) -> Option<&[Segment]> {
        self.lines.get(index).map(Vec::as_slice)
    }

    pub fn view(
        &self,
        timing: (Rotation, Instant, Motion),
        look: (&Palette, &'static str, Pixels),
    ) -> Div {
        let (rotation, now, motion) = timing;
        let (palette, mono, height) = look;
        let count = self.len();
        let current = rotation.index(now, count);
        let leaving = rotation.previous(now, count, motion);
        let progress = rotation.progress(now, count, motion);
        let frame = div().relative().overflow_hidden().h(height).w_full();
        let arriving = self
            .line(current)
            .map(|segments| slid(segments, (palette, mono), height * (1.0 - progress)));
        let departing = leaving
            .and_then(|index| self.line(index))
            .map(|segments| slid(segments, (palette, mono), -height * progress));
        frame.children(departing).children(arriving)
    }
}

fn slid(
    segments: &[Segment],
    (palette, mono): (&Palette, &'static str),
    offset: Pixels,
) -> Div {
    let texts = segments
        .iter()
        .map(|segment| text_of(segment, palette, mono));
    div()
        .absolute()
        .top(offset)
        .left_0()
        .flex()
        .items_center()
        .children(texts)
}

fn text_of(
    segment: &Segment,
    palette: &Palette,
    mono: &'static str,
) -> Div {
    let text = div()
        .text_color(segment.tone.color(palette))
        .child(segment.text.clone());
    if segment.mono {
        return text.font_family(mono);
    }
    text
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::{Badge, Tone};

    fn subtitle(
        text: &str,
        priority: i32,
    ) -> Item {
        let segment = Segment {
            text: text.to_owned(),
            tone: Tone::Muted,
            mono: false,
        };
        Item::Subtitle {
            segments: vec![segment],
            priority,
        }
    }

    fn badge() -> Item {
        Item::Badge(Badge {
            icon: None,
            text: Some("M".to_owned()),
            tone: Tone::Warning,
            tooltip: None,
            lead: false,
            compact: false,
        })
    }

    fn texts(subtitle: &Subtitle) -> Vec<String> {
        (0..subtitle.len())
            .filter_map(|at| subtitle.line(at))
            .map(|segments| segments.iter().map(|s| s.text.as_str()).collect())
            .collect()
    }

    #[test]
    fn subtitles_keep_the_order_the_engine_merged_them_in() {
        let cases = [
            ("none", vec![], vec![], false),
            (
                "one is static",
                vec![subtitle("main", 0)],
                vec!["main"],
                false,
            ),
            (
                "engine order is kept, not re-sorted",
                vec![
                    subtitle("b", 5),
                    subtitle("a", 1),
                    badge(),
                    subtitle("c", 1),
                ],
                vec!["b", "a", "c"],
                true,
            ),
        ];
        for (name, items, expected, rotating) in cases {
            let subtitle = Subtitle::from_items(&items);
            assert_eq!(texts(&subtitle), expected, "{name}");
            assert_eq!(subtitle.is_rotating(), rotating, "{name}");
            assert_eq!(subtitle.is_empty(), expected.is_empty(), "{name}");
        }
    }

    #[test]
    fn a_line_past_the_end_is_absent() {
        let subtitle = Subtitle::from_items(&[subtitle("a", 0)]);
        assert!(subtitle.line(1).is_none(), "out of range");
    }
}
