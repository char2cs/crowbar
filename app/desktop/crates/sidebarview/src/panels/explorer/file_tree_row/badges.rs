use gpui::{Div, InteractiveElement, ParentElement, Styled, div};
use slotview::Badges;
use ui::Palette;

use crate::sidebar::SPACE_SM;
use crate::slot_look::badges_view;

pub(crate) fn labelled(
    name: Div,
    letter: Option<Div>,
) -> Div {
    div()
        .flex()
        .flex_1()
        .min_w_0()
        .items_center()
        .gap(SPACE_SM)
        .child(name)
        .children(letter)
}

pub(crate) fn trailing(
    badges: &Badges<'_>,
    (mono, palette): (&'static str, &Palette),
) -> Option<Div> {
    let drawn = badges.trailing().any(|badge| badge.text.is_some());
    drawn.then(|| badges_view(badges, palette, mono).debug_selector(|| "row-badges".into()))
}

#[cfg(test)]
mod tests {
    use slotview::{Badge, Tone};
    use ui::{Surface, Theme};

    use super::*;

    fn badge(text: Option<&str>) -> Badge {
        Badge {
            icon: None,
            text: text.map(str::to_owned),
            tone: Tone::Warning,
            tooltip: None,
            lead: false,
            compact: false,
        }
    }

    #[test]
    fn only_badges_with_text_open_a_group_after_the_name() {
        let theme = Theme::default();
        let palette = &theme.palette(Surface::Chrome);
        let cases = [
            ("none", vec![], false),
            ("text-less", vec![badge(None)], false),
            ("letter", vec![badge(Some("M"))], true),
            ("counts", vec![badge(Some("+3")), badge(Some("-1"))], true),
        ];
        for (name, all, drawn) in cases {
            let group = trailing(&Badges::new(&all), ("mono", palette));
            assert_eq!(group.is_some(), drawn, "{name}");
        }
    }
}
