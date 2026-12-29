use gpui::{
    AnyElement, App, Div, InteractiveElement as _, ParentElement as _, Pixels, ScrollHandle,
    SharedString, Styled as _, Window, div, px,
};
use ui::{Dialog, DialogSize, DialogStyle, ScrollArea};

use crate::interaction::Intent;
use crate::interaction::Sink;

const INSET: Pixels = px(24.0);
const TITLE_PULL: Pixels = px(-10.0);
const LEAD_FOOT: Pixels = px(6.0);
const FOOT: Pixels = px(18.0);

pub(super) struct Sheet {
    pub(super) name: &'static str,
    pub(super) title: String,
    pub(super) lead: Option<AnyElement>,
    pub(super) content: Vec<AnyElement>,
    pub(super) footer: Div,
}

impl Sheet {
    pub(super) fn dialog(
        self,
        sink: &Sink,
        (window, cx): (&mut Window, &mut App),
    ) -> Dialog {
        let close = sink.clone();
        let name = self.name;
        let lead = self
            .lead
            .map(|lead| div().flex_none().px(INSET).pb(LEAD_FOOT).child(lead));
        let id = SharedString::from(format!("settings-{name}-list"));
        let scroll = window.use_keyed_state(id.clone(), cx, |_, _| ScrollHandle::new());
        let content = div().px(INSET).children(self.content);
        let list = div()
            .debug_selector(move || format!("{name}-list"))
            .flex()
            .flex_col()
            .min_h_0()
            .child(ScrollArea::new(id, scroll.read(cx), content).marking_overflow());
        let column = div()
            .flex()
            .flex_col()
            .min_h_0()
            .mt(TITLE_PULL)
            .pb(FOOT)
            .children(lead)
            .child(list);
        Dialog::new(SharedString::from(format!("settings-{name}")))
            .title(self.title)
            .style(DialogStyle::Plain)
            .size(DialogSize::Base)
            .body(div().flex().flex_col().max_h_full().child(column))
            .footer(self.footer)
            .on_close(move |window, cx| close.deliver(Intent::CloseDialog, (window, cx)))
    }
}

#[cfg(test)]
mod tests {
    use gpui::{
        IntoElement as _, Modifiers, MouseButton, TestAppContext, VisualTestContext, point, size,
    };

    use super::*;
    use crate::test_support::drawn;

    const LINE: Pixels = px(20.0);
    const THUMB_SIDE: Pixels = px(7.0);

    fn sheet(lines: usize) -> Sheet {
        let line = || div().h(LINE).flex_none().into_any_element();
        let first = div().debug_selector(|| "first".to_owned()).h(LINE);
        let rest = std::iter::repeat_with(line).take(lines - 1);
        Sheet {
            name: "test",
            title: "Title".to_owned(),
            lead: Some(div().h(LINE).into_any_element()),
            content: std::iter::once(first.into_any_element())
                .chain(rest)
                .collect(),
            footer: div().debug_selector(|| "foot".to_owned()).h(LINE),
        }
    }

    fn room(
        cx: &mut VisualTestContext,
        height: Pixels,
    ) -> Pixels {
        cx.simulate_resize(size(px(600.0), height));
        cx.run_until_parked();
        let list = cx.debug_bounds("test-list").unwrap();
        let foot = cx.debug_bounds("foot").unwrap();
        assert!(list.bottom() <= foot.top(), "{height}: {list:?} {foot:?}");
        assert!(foot.bottom() <= height, "{height}: {foot:?}");
        list.size.height
    }

    #[gpui::test]
    fn the_list_takes_what_it_needs_and_gives_way_before_the_footer_does(cx: &mut TestAppContext) {
        let sink = || Sink::new(|_, _, _| {});
        let short = drawn(cx, move |window, cx| sheet(3).dialog(&sink(), (window, cx)));
        assert_eq!(room(short, px(900.0)), LINE + LINE + LINE);
        let cx = drawn(cx, move |window, cx| {
            sheet(60).dialog(&sink(), (window, cx))
        });
        let tall = room(cx, px(900.0));
        let low = room(cx, px(300.0));
        assert!(low < tall && low > LINE, "{low} {tall}");
    }
    #[gpui::test]
    fn a_thumb_at_the_edge_of_the_card_pulls_a_list_that_overflows(cx: &mut TestAppContext) {
        let sink = || Sink::new(|_, _, _| {});
        let cx = drawn(cx, move |window, cx| {
            sheet(60).dialog(&sink(), (window, cx))
        });
        room(cx, px(300.0));
        let list = cx.debug_bounds("test-list").unwrap();
        let first = cx.debug_bounds("first").unwrap();
        let thumb = point(list.right() - THUMB_SIDE, list.top() + px(10.0));
        assert!(first.right() < thumb.x, "the thumb is beside the text");
        let pulled = thumb + point(px(0.0), LINE);
        cx.simulate_mouse_down(thumb, MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_move(pulled, Some(MouseButton::Left), Modifiers::none());
        cx.run_until_parked();
        assert!(cx.debug_bounds("first").unwrap().top() < first.top() - LINE);
    }
}
