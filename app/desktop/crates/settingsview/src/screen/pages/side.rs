mod card_view;

use gpui::{Div, InteractiveElement as _, ParentElement as _, Pixels, Styled as _, div, px};
use settings::Card;
use ui::Theme;

use crate::frame::COLUMN;
use crate::screen::pages::side::card_view::card_view;

const WIDTH: Pixels = px(220.0);
const BESIDE: Pixels = px(28.0);
const TOP: Pixels = px(6.0);
const UNDER: Pixels = px(24.0);
const GAP: Pixels = px(12.0);
const CARD_MIN: Pixels = px(190.0);

pub(super) fn beside(
    main: Div,
    cards: &[Card],
    theme: &Theme,
) -> Div {
    let side = stack(cards.iter(), theme)
        .debug_selector(|| "page-side".to_owned())
        .flex_none()
        .w(WIDTH)
        .pt(TOP);
    div()
        .flex()
        .items_start()
        .gap(BESIDE)
        .w_full()
        .max_w(COLUMN + BESIDE + WIDTH)
        .child(main.flex_1().min_w_0().max_w(COLUMN))
        .child(side)
}

pub(super) fn above(
    main: Div,
    (cards, room): (&[Card], Pixels),
    theme: &Theme,
) -> Div {
    let column = div().flex().flex_col().w_full().max_w(COLUMN).child(main);
    if cards.is_empty() {
        return column;
    }
    let count = columns(cards.len(), room);
    let stacks = (0..count).map(|at| {
        stack(cards.iter().skip(at).step_by(count), theme)
            .flex_1()
            .min_w_0()
    });
    let grid = div()
        .debug_selector(|| "page-side".to_owned())
        .flex()
        .items_start()
        .gap(GAP)
        .mt(UNDER)
        .children(stacks);
    column.child(grid)
}

fn stack<'a>(
    cards: impl Iterator<Item = &'a Card>,
    theme: &Theme,
) -> Div {
    div()
        .flex()
        .flex_col()
        .gap(GAP)
        .children(cards.map(|card| card_view(card, theme)))
}

fn columns(
    cards: usize,
    room: Pixels,
) -> usize {
    std::iter::successors(Some(CARD_MIN), |held| Some(*held + GAP + CARD_MIN))
        .take(cards)
        .take_while(|needed| *needed <= room)
        .count()
        .max(1)
}

#[cfg(test)]
mod tests {
    use gpui::{Bounds, TestAppContext, VisualTestContext, size};
    use settings::{CardSource, EXTENSION_RECORDS, Fact, Line, Record};

    use super::*;
    use crate::screen::pages::records::test_support::{extension_backend, open_backed};

    #[test]
    fn as_many_columns_as_fit_190_pixels_each_and_never_more_than_the_cards() {
        const CASES: &[(usize, f32, usize)] = &[
            (3, 640.0, 3),
            (3, 448.0, 2),
            (3, 392.0, 2),
            (3, 391.0, 1),
            (2, 640.0, 2),
            (3, 80.0, 1),
        ];
        for &(cards, room, expected) in CASES {
            assert_eq!(columns(cards, px(room)), expected, "{cards} in {room}");
        }
    }

    fn cards() -> Vec<Card> {
        let fact = |label: &str| Fact::new(label, Line::plain("8"));
        vec![
            Card::new("Activity").fact(fact("State")),
            Card::new("Programs").fact(fact("Git")).fact(fact("Forge")),
            Card::new("About").fact(fact("Version")),
        ]
    }

    fn informed(cx: &mut TestAppContext) -> &mut VisualTestContext {
        let backend = extension_backend(vec![(EXTENSION_RECORDS, vec![Record::new("git", "Git")])])
            .with_cards(CardSource::Extension("git".to_owned()), cards());
        let (_harness, cx) = open_backed(cx, "extension-git", (backend, None));
        cx
    }

    fn resized(
        cx: &mut VisualTestContext,
        width: f32,
    ) {
        cx.simulate_resize(size(px(width), px(900.0)));
        cx.run_until_parked();
    }

    fn at(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> Bounds<Pixels> {
        cx.debug_bounds(selector).unwrap()
    }

    #[gpui::test]
    fn the_cards_stand_beside_a_pane_of_1040_or_more(cx: &mut TestAppContext) {
        let cx = informed(cx);
        for pane in [1200.0, 1040.0] {
            resized(cx, pane);
            let main = at(cx, "settings-page-extension-git");
            let side = at(cx, "page-side");
            assert_eq!(side.size.width, WIDTH, "{pane}");
            assert_eq!(side.left() - main.right(), BESIDE, "{pane}");
            assert_eq!(side.top(), main.top(), "{pane}");
        }
    }

    #[gpui::test]
    fn the_cards_run_under_a_narrower_page_as_wide_as_it_is(cx: &mut TestAppContext) {
        let cx = informed(cx);
        for pane in [1039.0, 700.0, 500.0] {
            resized(cx, pane);
            let main = at(cx, "settings-page-extension-git");
            let side = at(cx, "page-side");
            assert_eq!(side.left(), main.left(), "{pane}");
            assert_eq!(side.right(), main.right(), "{pane}");
            assert_eq!(side.top() - main.bottom(), UNDER, "{pane}");
        }
    }

    #[gpui::test]
    fn under_the_page_the_third_card_fills_in_below_the_first(cx: &mut TestAppContext) {
        let cx = informed(cx);
        resized(cx, 704.0);
        let (activity, programs) = (at(cx, "card-Activity"), at(cx, "card-Programs"));
        let about = at(cx, "card-About");
        assert_eq!(activity.top(), programs.top());
        assert_eq!(programs.left() - activity.right(), GAP);
        assert_eq!(about.left(), activity.left());
        assert_eq!(about.top() - activity.bottom(), GAP);
    }
}
