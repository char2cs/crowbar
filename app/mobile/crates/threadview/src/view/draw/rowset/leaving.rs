use gpui::{
    AnyElement, InteractiveElement, IntoElement, ParentElement, StatefulInteractiveElement, Styled,
    WeakEntity, div, font, px,
};
use sidebar::Row;
use ui::{Icon, IconName};

use crate::look::Look;
use crate::look::face::label::Label;
use crate::look::face::{NAME, NAME_LINE};
use crate::look::sight::Sight;
use crate::look::sights::Sights;
use crate::look::thing::Thing;
use crate::view::View;
use crate::view::draw::rowset::tell;

const FINGER: f32 = 44.0;
const SHELL_GAP: f32 = 12.0;
const GONE: f32 = 0.6;
const BAR: f32 = 2.0;
const BAR_SIDE: f32 = 12.0;
const BAR_CORNER: f32 = 1.0;
const KEEP: &str = "keep";

pub(crate) struct Leaving<'a> {
    pub(crate) look: &'a Look,
    pub(crate) sights: &'a Sights,
    pub(crate) view: &'a WeakEntity<View>,
}

impl Leaving<'_> {
    pub(crate) fn parts(
        &self,
        row: &Row,
        (left, room): (f32, f32),
    ) -> impl IntoIterator<Item = AnyElement> + use<> {
        let look = self.look;
        let name = gone_label(row, look)
            .drawn(look, room - FINGER - SHELL_GAP)
            .flex_1()
            .min_w_0()
            .line_through()
            .opacity(GONE);
        let drained = div()
            .h_full()
            .w(gpui::relative(left))
            .rounded(px(BAR_CORNER))
            .bg(look.palette.destructive());
        let bar = div()
            .absolute()
            .left(px(BAR_SIDE))
            .right(px(BAR_SIDE))
            .bottom(px(BAR))
            .h(px(BAR))
            .child(drained);
        [
            name.into_any_element(),
            self.keep(row),
            bar.into_any_element(),
        ]
    }

    fn keep(
        &self,
        row: &Row,
    ) -> AnyElement {
        let look = self.look;
        let (view, id) = (self.view.clone(), row.id.clone());
        let keep = div()
            .id("keep")
            .relative()
            .flex()
            .flex_none()
            .items_center()
            .justify_center()
            .size(px(FINGER))
            .on_click(move |_, _, cx| tell(&view, cx, |view, cx| view.keep(&id, cx)))
            .child(Icon::new(IconName::ArrowUUpLeft).color(look.ink()));
        let named = Sight::button(
            format!("Keep {}", row.shown_label()),
            Thing::Other(format!("{KEEP} {}", row.id.as_str())),
        );
        self.sights.note(keep, named).into_any_element()
    }
}

fn gone_label<'a>(
    row: &'a Row,
    look: &Look,
) -> Label<'a> {
    Label::of(row.shown_label(), font(look.text), (NAME, NAME_LINE))
}

pub(crate) fn more_of_a_gone_row(
    row: &Row,
    room: f32,
    look: &Look,
) -> f32 {
    gone_label(row, look).more(look, room - FINGER - SHELL_GAP)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::{RemovalTray, RowId};
    use ui::{Surface, Theme};

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_row_on_its_way_out_offers_only_to_be_kept(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let row = RowId::from("locks");
        screen
            .view
            .update(screen.cx, |view, cx| view.request_removal(&row, cx));
        screen.wait(RemovalTray::DRAIN / 2);
        assert_eq!(screen.element("keep locks").label, "Keep Lock files");
        assert!(!screen.ids("row").contains(&"home locks".to_owned()));
        screen.press("keep locks");
        assert_eq!(screen.element("row home locks").label, "Lock files");
    }

    #[gpui::test]
    fn the_bar_of_a_removed_row_keeps_to_the_inside_of_it(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let row = RowId::from("locks");
        let frame = screen.element("row home locks").frame;
        screen
            .view
            .update(screen.cx, |view, cx| view.request_removal(&row, cx));
        screen.draw();
        let scale = screen.cx.update(|window, _| window.scale_factor());
        let red = |window: &mut gpui::Window, cx: &mut gpui::App| {
            Theme::of(window, cx).palette(Surface::Window).destructive()
        };
        let red = screen.cx.update(red);
        let quads = screen.cx.update(|window, _| window.painted_quads());
        let bars = quads
            .into_iter()
            .filter(|quad| quad.background == red.into());
        let sides = bars.map(|quad| {
            let bar = quad.bounds;
            [bar.left(), bar.right(), bar.top(), bar.bottom()].map(|at| at.as_f32() / scale)
        });
        let mut bars: Vec<_> = sides.collect();
        bars.dedup();
        let (left, right) = (f32::from(frame.left()), f32::from(frame.right()));
        let end = f32::from(frame.bottom());
        assert_eq!(bars, [[left + 12.0, right - 12.0, end - 4.0, end - 2.0]]);
    }
}
