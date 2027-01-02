use gpui::{
    AnyElement, InteractiveElement, IntoElement, ParentElement, StatefulInteractiveElement, Styled,
    WeakEntity, div, px,
};
use sidebar::Row;
use ui::{Icon, IconName};

use crate::look::Look;
use crate::look::face::{NAME, NAME_LINE};
use crate::look::sight::Sight;
use crate::look::sights::Sights;
use crate::look::thing::Thing;
use crate::view::View;
use crate::view::draw::rowset::tell;

const FINGER: f32 = 44.0;
const GONE: f32 = 0.6;
const BAR: f32 = 2.0;
const BAR_SIDE: f32 = 12.0;
const BAR_CORNER: f32 = 1.0;
pub(crate) const KEEP: &str = "keep";

pub(crate) struct Leaving<'a> {
    pub(crate) look: &'a Look,
    pub(crate) sights: &'a Sights,
    pub(crate) view: &'a WeakEntity<View>,
    pub(crate) keeps: &'static str,
}

impl Leaving<'_> {
    pub(crate) fn parts(
        &self,
        row: &Row,
        left: f32,
    ) -> impl IntoIterator<Item = AnyElement> + use<> {
        let look = self.look;
        let name = div()
            .flex_1()
            .min_w_0()
            .truncate()
            .line_through()
            .opacity(GONE)
            .text_size(Look::size(NAME))
            .line_height(look.points(NAME_LINE))
            .child(row.shown_label().to_owned());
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
            Thing::Other(format!("{} {}", self.keeps, row.id.as_str())),
        );
        self.sights.note(keep, named).into_any_element()
    }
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
