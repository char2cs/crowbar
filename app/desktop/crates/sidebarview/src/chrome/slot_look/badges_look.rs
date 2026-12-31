use gpui::{Div, IntoElement, ParentElement, Pixels, Styled, div, px};
use slotview::Badges;
use ui::Palette;
use ui::text_size;

use ideshell::tone_color;

const TIGHT_GAP: Pixels = px(2.0);
const LOOSE_GAP: Pixels = px(4.0);
const BADGE_TEXT_SIZE: gpui::Rems = text_size::of(11.0);

fn gap(badges: &Badges<'_>) -> Pixels {
    if badges.is_compact() {
        return TIGHT_GAP;
    }
    LOOSE_GAP
}

pub(crate) fn badges_view(
    badges: &Badges<'_>,
    palette: &Palette,
    mono: &'static str,
) -> Div {
    let texts = badges
        .trailing()
        .filter_map(|badge| Some((badge.text.as_deref()?, badge.tone)));
    div()
        .flex()
        .flex_none()
        .items_center()
        .gap(gap(badges))
        .font_family(mono)
        .text_size(BADGE_TEXT_SIZE)
        .children(texts.map(|(text, tone)| {
            div()
                .text_color(tone_color(tone, palette))
                .child(text.to_owned())
                .into_element()
        }))
}

#[cfg(test)]
mod tests {
    use slotview::{Badge, Tone};

    use super::*;

    fn compact_badge() -> Badge {
        Badge {
            icon: None,
            text: Some("+2".to_owned()),
            tone: Tone::Positive,
            tooltip: None,
            lead: false,
            compact: true,
        }
    }

    #[test]
    fn compact_badges_select_the_tight_gap() {
        let cases = [
            ("none", vec![], LOOSE_GAP),
            (
                "loose",
                vec![Badge {
                    compact: false,
                    ..compact_badge()
                }],
                LOOSE_GAP,
            ),
            ("compact", vec![compact_badge(), compact_badge()], TIGHT_GAP),
        ];
        for (name, all, expected) in cases {
            assert_eq!(gap(&Badges::new(&all)), expected, "{name}");
        }
    }
}
