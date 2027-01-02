use gpui::font;
use sidebar::{ProjectTree, Row};

use crate::look::Look;
use crate::look::face::Face;
use crate::look::face::fit::seat::Seat;
use crate::look::face::label::Label;
use crate::page::line::Line;
use crate::page::tally::Tally;
use crate::view::draw::rowset::leaving::more_of_a_gone_row;
use crate::view::draw::rowset::plain::{more_of_a_press, more_of_a_title};

pub(crate) const FINGER: f32 = 44.0;
pub(crate) const SIDE: f32 = 8.0;
pub(crate) const STEP: f32 = 18.0;
pub(crate) const GAP: f32 = 12.0;
pub(crate) const COUNT: f32 = 15.0;
pub(crate) const SMALL: f32 = 14.0;
pub(crate) const ICON: f32 = 16.0;
const HEAD_LINE: f32 = 22.6;

pub(crate) fn height(
    line: &Line,
    tree: &ProjectTree,
    (width, look): (f32, &Look),
) -> impl Fn(f32) -> f32 {
    let row = line.row().and_then(|at| tree.rows.get(at));
    let room = room(line.indent(), (width, look));
    move |usual| match (line, row) {
        (Line::Thread { .. }, Some(row)) => {
            Face::of(row).height(look, Seat { room, end: 0.0 }, usual)
        },
        (Line::Folder { tally, .. }, Some(row)) => {
            let end = end_of((row, *tally), look);
            Face::tallied(row, *tally).height(look, Seat { room, end }, usual)
        },
        (Line::Heading { .. }, Some(row)) => {
            usual + head_label(row, look).more(look, room_of_a_head(width, look))
        },
        (Line::Gone { .. }, Some(row)) => usual + more_of_a_gone_row(row, room, look),
        (Line::Title { name, route }, _) => usual + more_of_a_title((name, route), width, look),
        (Line::Press { label, .. }, _) => usual + more_of_a_press(label, width, look),
        _ => usual,
    }
}

pub(crate) fn head_label<'a>(
    row: &'a Row,
    look: &Look,
) -> Label<'a> {
    Label::of(row.shown_label(), font(look.mono), (SMALL, HEAD_LINE))
}

pub(crate) fn room_of_a_head(
    width: f32,
    look: &Look,
) -> f32 {
    room(0, (width, look)) - f32::from(look.picture(ICON)) - GAP
}

pub(crate) fn room(
    indent: u8,
    (width, look): (f32, &Look),
) -> f32 {
    let margins = STEP.mul_add(f32::from(indent), 2.0 * SIDE) * look.scale;
    width - margins - 2.0 * GAP
}

pub(crate) fn end_of(
    (row, tally): (&Row, Tally),
    look: &Look,
) -> f32 {
    let count = (tally.threads > 0).then(|| tally.threads.to_string());
    let counted = count.map(|count| look.width(&count, font(look.text), COUNT) + GAP);
    let end = counted.unwrap_or_default() + f32::from(look.picture(SMALL));
    let leads_in = row.view.is_some() && tally.threads > 0;
    let least = FINGER * f32::from(u8::from(leads_in));
    end.max(least) + GAP
}

#[cfg(test)]
mod tests {

    use gpui::{Bounds, Pixels, TestAppContext, px};
    use sidebar::{ProjectTree, RowId};
    use slotview::{Badge, Tone};

    use super::*;
    use crate::test_support::look::look_at;
    use crate::test_support::rows::{home, subtitle, thread, waiting, working};
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    const USUAL: f32 = 54.0;

    #[gpui::test]
    fn a_line_is_higher_than_usual_only_at_an_accessibility_size(cx: &mut TestAppContext) {
        let tree = ProjectTree {
            rows: vec![thread("a", 0, "Open the gate of the old lighthouse")],
            ..ProjectTree::default()
        };
        let line = Line::Thread { at: 0, indent: 0 };
        for (scale, is_higher) in [(1.0, false), (1.35, false), (3.0, true)] {
            let look = look_at(scale, cx);
            let high = height(&line, &tree, (402.0, &look))(USUAL);
            assert_eq!(high > USUAL, is_higher, "{scale}: {high}");
        }
    }

    const LONG: &str = "Round the prices of the warehouse to cents";
    const COUNT_OF_LINES: &str = "+1248";
    const SIZES: [f32; 5] = [28.0, 33.0, 40.0, 47.0, 53.0];

    fn long_rows() -> Vec<Row> {
        let mut rows = waiting(working(home(), &["dark", "drafts"]), &["stops", "locks"]);
        for row in &mut rows {
            row.label = format!("{LONG} {}", row.id.as_str());
            row.subtitle = subtitle(&["feature/the-prices-of-the-warehouse", "2 checks"]);
            row.badges = [COUNT_OF_LINES, "-312"].map(counted).to_vec();
        }
        rows
    }

    fn counted(text: &str) -> Badge {
        Badge {
            icon: None,
            text: Some(text.to_owned()),
            tone: Tone::Positive,
            tooltip: None,
            lead: false,
            compact: false,
        }
    }

    fn drawn_of(
        screen: &mut Screen<'_>,
        id: &str,
    ) -> Vec<Bounds<Pixels>> {
        let parts = [
            format!("name {id}"),
            format!("detail {id}"),
            format!("label {LONG} {id}"),
        ];
        let bounds = parts.map(|part| screen.cx.debug_bounds(leaked(part)));
        bounds.into_iter().flatten().collect()
    }

    fn assert_held(
        screen: &mut Screen<'_>,
        kind: &str,
        at: &str,
    ) -> usize {
        let rows = screen.ids(kind);
        for id in &rows {
            let row = screen.element(&format!("{kind} {id}")).frame;
            let drawn = drawn_of(screen, id.trim_start_matches("home "));
            assert!(!drawn.is_empty(), "{at}: {id} has no name");
            let low = drawn
                .iter()
                .map(Bounds::bottom)
                .fold(row.top(), Pixels::max);
            let wide = drawn
                .iter()
                .map(Bounds::right)
                .fold(row.left(), Pixels::max);
            assert!(
                low <= row.bottom() + px(0.5),
                "{at}: {id} {drawn:?} {row:?}"
            );
            assert!(wide <= row.right(), "{at}: {id} {drawn:?} {row:?}");
        }
        rows.len()
    }

    fn held_at(
        screen: &mut Screen<'_>,
        size: f32,
    ) -> usize {
        large(screen, size);
        assert_held(screen, "row", &size.to_string())
    }

    fn leaked(selector: String) -> &'static str {
        Box::leak(selector.into_boxed_str())
    }

    fn large(
        screen: &mut Screen<'_>,
        size: f32,
    ) {
        let rem = px(16.0 * size / 17.0);
        screen.cx.simulate_resize(gpui::size(px(402.0), px(6000.0)));
        screen.cx.update(|window, _| window.set_rem_size(rem));
        screen.refresh();
    }

    #[gpui::test]
    fn every_name_stays_whole_within_its_row_at_every_accessibility_size(cx: &mut TestAppContext) {
        let shell = Shell::new(vec![(project("here", "home"), long_rows())]);
        let mut screen = Screen::open(cx, shell);
        let pages = [None, Some("row home crowbar"), Some("row home main")];
        for (row, least) in pages.into_iter().zip([3, 5, 3]) {
            large(&mut screen, 17.0);
            row.inspect(|row| screen.press(row));
            let sizes = SIZES.map(|size| held_at(&mut screen, size));
            assert!(
                sizes.iter().all(|held| *held >= least),
                "{row:?}: {sizes:?}"
            );
        }
    }

    #[gpui::test]
    fn what_is_found_and_what_is_on_its_way_out_grow_as_well(cx: &mut TestAppContext) {
        let shell = Shell::new(vec![(project("here", "home"), long_rows())]);
        let mut screen = Screen::open(cx, shell);
        let gone = RowId::from("locks");
        screen
            .view
            .update(screen.cx, |view, cx| view.request_removal(&gone, cx));
        for size in SIZES {
            large(&mut screen, size);
            let name = leaked(format!("label {LONG} locks"));
            let name = screen.cx.debug_bounds(name).expect("the name");
            let keep = screen.element("keep locks").frame;
            assert!(name.right() <= keep.left(), "{size}: {name:?} {keep:?}");
            assert!(
                name.size.height > px(22.0 * size / 17.0),
                "{size}: {name:?}"
            );
        }
        screen.pull_search();
        screen.cx.simulate_input("round");
        for size in SIZES {
            large(&mut screen, size);
            assert!(assert_held(&mut screen, "found", "search") > 3);
        }
    }

    #[gpui::test]
    fn a_number_is_never_cut_however_large_the_text_is(cx: &mut TestAppContext) {
        let mut row = long_rows().remove(2);
        row.subtitle = subtitle(&[]);
        row.badges.truncate(1);
        let shell = Shell::new(vec![(project("here", "home"), vec![row])]);
        let mut screen = Screen::open(cx, shell);
        let number = leaked(format!("mark {COUNT_OF_LINES}"));
        large(&mut screen, 17.0);
        let usual = screen.cx.debug_bounds(number).expect("the number");
        for size in SIZES {
            large(&mut screen, size);
            let wide = f32::from(usual.size.width) * size / 17.0;
            let mark = screen.cx.debug_bounds(number).expect("the number");
            let row = screen.element("row home drafts").frame;
            assert!(
                f32::from(mark.size.width) >= wide - 1.0,
                "{size}: {mark:?} {wide}"
            );
            assert!(mark.right() <= row.right(), "{size}: {mark:?} {row:?}");
            assert!(mark.bottom() <= row.bottom(), "{size}: {mark:?} {row:?}");
        }
    }
}
