use gpui::{
    Div, FontWeight, InteractiveElement as _, ParentElement as _, Pixels, Styled as _, div, px,
};
use settings::{Card, Fact, Line, Tone};
use ui::{Surface, Theme, radius, text_size};

use crate::screen::pages::records::tone_ink;

const INSET: Pixels = px(14.0);
const ENDS: Pixels = px(12.0);
const TITLE_FOOT: Pixels = px(6.0);
const SMALL: gpui::Rems = text_size::of(12.0);
const SMALL_LINE: gpui::Rems = text_size::of(16.0);
const FACT: gpui::Rems = text_size::of(12.5);
const FACT_LINE: gpui::Rems = text_size::of(17.0);
const FACT_ENDS: Pixels = px(4.0);
const FACT_GAP: Pixels = px(12.0);
const NOTE_FOOT: Pixels = px(4.0);
const LABEL_SHARE: f32 = 0.6;

pub(super) fn card_view(
    card: &Card,
    theme: &Theme,
) -> Div {
    let palette = theme.palette(Surface::Window);
    let selector = format!("card-{}", card.title());
    let title = div()
        .mb(TITLE_FOOT)
        .text_size(SMALL)
        .line_height(SMALL_LINE)
        .font_weight(FontWeight::MEDIUM)
        .text_color(palette.muted_foreground())
        .child(card.title().to_owned());
    let facts = card
        .facts()
        .iter()
        .map(|fact| fact_view(card.title(), fact, theme));
    let lines = card.lines().iter().map(|line| note_view(line, theme));
    div()
        .debug_selector(move || selector)
        .px(INSET)
        .py(ENDS)
        .rounded(radius::XL)
        .border_1()
        .border_color(palette.border())
        .bg(palette.popover())
        .font_family(theme.ui_family())
        .child(title)
        .children(facts)
        .children(lines)
}

fn fact_view(
    card: &str,
    fact: &Fact,
    theme: &Theme,
) -> Div {
    let selector = format!("fact-{card}-{}", fact.label());
    let valued = format!("{selector}-value");
    let label = div()
        .flex_none()
        .max_w(gpui::relative(LABEL_SHARE))
        .text_color(theme.palette(Surface::Window).foreground())
        .child(fact.label().to_owned());
    let value = div()
        .debug_selector(move || valued)
        .min_w_0()
        .text_right()
        .text_color(ink(fact.value(), theme))
        .child(fact.value().text().to_owned());
    let row = div()
        .debug_selector(move || selector)
        .flex()
        .items_baseline()
        .justify_between()
        .gap(FACT_GAP)
        .py(FACT_ENDS)
        .text_size(FACT)
        .line_height(FACT_LINE)
        .child(label)
        .child(value);
    let notes = fact.notes().iter().map(|note| note_view(note, theme));
    div().child(row).children(notes)
}

fn note_view(
    line: &Line,
    theme: &Theme,
) -> Div {
    div()
        .mb(NOTE_FOOT)
        .text_size(SMALL)
        .line_height(SMALL_LINE)
        .text_color(ink(line, theme))
        .child(line.text().to_owned())
}

fn ink(
    line: &Line,
    theme: &Theme,
) -> gpui::Hsla {
    match line.tone() {
        Tone::Warning | Tone::Error => tone_ink(line.tone(), theme),
        Tone::Neutral | Tone::Success | Tone::Pending => {
            theme.palette(Surface::Window).muted_foreground()
        },
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::measure;

    #[test]
    fn only_a_warning_or_an_error_is_coloured() {
        let theme = Theme::default();
        let muted = theme.palette(Surface::Window).muted_foreground();
        let quiet = [Tone::Neutral, Tone::Success, Tone::Pending];
        for tone in quiet {
            assert_eq!(
                ink(&Line::plain("x").toned(tone), &theme),
                muted,
                "{tone:?}"
            );
        }
        for tone in [Tone::Warning, Tone::Error] {
            assert_ne!(
                ink(&Line::plain("x").toned(tone), &theme),
                muted,
                "{tone:?}"
            );
        }
    }

    #[gpui::test]
    fn each_fact_adds_a_25_pixel_row_and_its_note_a_line_under_it(cx: &mut TestAppContext) {
        let fact = |label: &str| Fact::new(label, Line::plain("OK"));
        let two = Card::new("Descriptors").fact(fact("One")).fact(fact("Two"));
        let noted = Card::new("Descriptors")
            .fact(fact("One"))
            .fact(fact("Two").note(Line::plain("Fix")));
        let heights = [two, noted].map(|card| {
            let bounds = measure(cx, move |window, cx| {
                div()
                    .w(px(220.0))
                    .child(card_view(&card, &Theme::of(window, cx)))
            });
            f32::from(bounds.size.height)
        });
        let frame = 2.0 + 24.0 + 16.0 + 6.0;
        assert_eq!(heights, [frame + 50.0, frame + 50.0 + 20.0]);
    }

    #[gpui::test]
    fn a_long_value_wraps_inside_the_card(cx: &mut TestAppContext) {
        let words = "a value with far more words than one line of the card can hold at once";
        let long = Card::new("Programs").fact(Fact::new("GitLab CLI", Line::plain(words)));
        let bounds = measure(cx, move |window, cx| {
            div()
                .w(px(220.0))
                .child(card_view(&long, &Theme::of(window, cx)))
        });
        assert_eq!(bounds.size.width, px(220.0));
        assert!(bounds.size.height > px(48.0 + 25.0), "{bounds:?}");
    }
}
