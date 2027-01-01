use gpui::font;
use sidebar::{ProjectTree, Row};

use crate::look::Look;
use crate::look::face::Face;
use crate::page::line::Line;
use crate::page::tally::Tally;
use crate::view::draw::rowset::rows::{COUNT, FINGER, GAP, SIDE, SMALL, STEP};

pub(crate) fn height(
    line: &Line,
    tree: &ProjectTree,
    (width, look): (f32, &Look),
) -> impl Fn(f32) -> f32 {
    let row = line.row().and_then(|at| tree.rows.get(at));
    let margins = STEP.mul_add(f32::from(line.indent()), 2.0 * SIDE) * look.scale;
    let room = width - margins - 2.0 * GAP;
    move |usual| match (line, row) {
        (Line::Thread { .. }, Some(row)) => Face::of(row).height(look, room, usual),
        (Line::Folder { tally, .. }, Some(row)) => {
            let face = Face::tallied(row, *tally);
            face.height(look, room - end_of((row, *tally), look), usual)
        },
        _ => usual,
    }
}

fn end_of(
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
    use std::time::Instant;

    use gpui::{TestAppContext, px};
    use sidebar::ProjectTree;
    use ui::{Motion, Rotation};

    use super::*;
    use crate::look::turns::Turns;
    use crate::test_support::rows::thread;

    const USUAL: f32 = 54.0;

    #[gpui::test]
    fn a_line_is_higher_than_usual_only_at_an_accessibility_size(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let cx = cx.add_empty_window();
        let tree = ProjectTree {
            rows: vec![thread("a", 0, "Open the gate of the old lighthouse")],
            ..ProjectTree::default()
        };
        let line = Line::Thread { at: 0, indent: 0 };
        for (scale, is_higher) in [(1.0, false), (1.35, false), (3.0, true)] {
            cx.update(|window, _| window.set_rem_size(px(16.0 * scale)));
            let now = Instant::now();
            let turns = Turns::new(Rotation::new(now), now, Motion::default());
            let look = cx.update(|window, cx| Look::of(window, cx, turns));
            let high = height(&line, &tree, (402.0, &look))(USUAL);
            assert_eq!(high > USUAL, is_higher, "{scale}: {high}");
        }
    }
}
