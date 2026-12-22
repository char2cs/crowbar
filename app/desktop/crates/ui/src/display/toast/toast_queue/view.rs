use std::rc::Rc;

use gpui::prelude::FluentBuilder as _;
use gpui::{
    App, Context, Div, Entity, InteractiveElement as _, IntoElement, MouseButton, MouseDownEvent,
    MouseMoveEvent, MouseUpEvent, ParentElement as _, Render, Stateful,
    StatefulInteractiveElement as _, Styled as _, Window, div, px,
};

use crate::display::toast::Toast;
use crate::display::toast::toast_queue::ToastQueue;
use crate::display::toast::toast_queue::record::entry::Entry;
use crate::display::toast::toast_queue::record::toast_id::ToastId;
use crate::display::toast::toast_queue::record::toast_placement::ToastPlacement;
use crate::display::toast::toast_queue::surface::toast_side::ToastSide;
use crate::foundation::ClickTarget as _;
use crate::foundation::CloseHandler;
use crate::foundation::Pose;
use crate::foundation::design::tokens::space::spacing;

const FLOATING_WIDTH: f32 = 288.0;
const FLOATING_INSET: f32 = 16.0;

fn column(placement: ToastPlacement) -> Div {
    let base = div().absolute().flex().gap(spacing::STEP_2);
    match placement {
        ToastPlacement::Docked(_) => base
            .left_0()
            .right_0()
            .bottom_0()
            .p(spacing::STEP_2)
            .flex_col_reverse(),
        ToastPlacement::Floating(side) => base
            .w(px(FLOATING_WIDTH))
            .bottom(px(FLOATING_INSET))
            .flex_col()
            .when(side == ToastSide::Left, |column| {
                column.left(px(FLOATING_INSET))
            })
            .when(side == ToastSide::Right, |column| {
                column.right(px(FLOATING_INSET))
            }),
    }
}

fn close_handler(
    queue: Entity<ToastQueue>,
    id: ToastId,
) -> CloseHandler {
    Rc::new(move |_, cx| queue.update(cx, |queue, cx| queue.dismiss(id, cx)))
}

fn card(
    entry: &Entry,
    cx: &mut Context<'_, ToastQueue>,
) -> Stateful<Div> {
    let id = entry.id;
    let toast = Toast::new(("toast", id.0), entry.kind, entry.message.clone())
        .when_some(entry.title.clone(), Toast::title)
        .updated(entry.updates)
        .full_width()
        .on_close(close_handler(cx.entity(), id))
        .when(entry.leaving, Toast::leaving);
    let start = cx.listener(move |queue, event: &MouseDownEvent, window, _| {
        window.prevent_default();
        queue.begin_swipe(id, event.position);
    });
    let end = cx.listener(|queue, _: &MouseUpEvent, _, _| queue.swipe = None);
    let ended = cx.listener(|queue, _: &MouseUpEvent, _, _| queue.swipe = None);
    let drag = cx.listener(|queue, event: &MouseMoveEvent, _, cx| {
        queue.drag_swipe(event.position, cx);
    });
    div()
        .id(("toast-swipe", id.0))
        .w_full()
        .click_target()
        .on_mouse_down(MouseButton::Left, start)
        .on_mouse_move(drag)
        .on_mouse_up(MouseButton::Left, end)
        .on_mouse_up_out(MouseButton::Left, ended)
        .child(toast)
}

fn follow_pointer(queue: Entity<ToastQueue>) -> impl Fn(&bool, &mut Window, &mut App) + 'static {
    move |hovered, _, cx| point(&queue, Pose::from(*hovered), cx)
}

fn point(
    queue: &Entity<ToastQueue>,
    pointer: Pose,
    cx: &mut App,
) {
    queue.update(cx, |queue, cx| queue.follow_pointer(pointer, cx));
}

impl Render for ToastQueue {
    fn render(
        &mut self,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let shown: Vec<_> = visible(&self.entries, self.placement.limit())
            .into_iter()
            .map(|entry| card(entry, cx))
            .collect();
        column(self.placement)
            .id("toast-column")
            .on_hover(follow_pointer(cx.entity()))
            .children(shown)
    }
}

fn visible(
    entries: &[Entry],
    limit: Option<usize>,
) -> Vec<&Entry> {
    let Some(limit) = limit else {
        return entries.iter().collect();
    };
    let pinned = entries.iter().filter(|entry| entry.is_pinned()).count();
    let transient = entries.iter().filter(|entry| !entry.is_pinned());
    let shown: Vec<_> = transient
        .take(limit.saturating_sub(pinned))
        .map(|entry| entry.id)
        .collect();
    entries
        .iter()
        .filter(|entry| entry.is_pinned() || shown.contains(&entry.id))
        .collect()
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{AppContext as _, Entity, Modifiers, MouseButton, TestAppContext, point};

    use super::*;
    use crate::display::toast::toast_kind::ToastKind;
    use crate::display::toast::toast_queue::record::toast_content::ToastContent;
    use crate::display::toast::toast_queue::record::toast_id::ToastId;
    use crate::display::toast::toast_queue::record::toast_lifetime::ToastLifetime;
    use crate::display::toast::toast_queue::record::toast_placement::ToastPlacement;
    use crate::testing::test_support::probe::open;

    const WIDTH: f32 = 272.0;
    const HEIGHT: f32 = 300.0;
    const CARD: f32 = 46.0;
    const GAP: f32 = 8.0;

    fn stacked(
        count: usize,
        cx: &mut TestAppContext,
    ) -> Entity<ToastQueue> {
        let queue = cx.new(|_| ToastQueue::new(ToastPlacement::Docked(ToastSide::Left)));
        for index in 0..count {
            let content = ToastContent::new(ToastKind::Info, format!("Toast {index}"));
            queue.update(cx, |queue, cx| queue.push(content, ToastLifetime::Auto, cx));
        }
        queue
    }

    fn show<'a>(
        queue: &Entity<ToastQueue>,
        cx: &'a mut TestAppContext,
    ) -> &'a mut gpui::VisualTestContext {
        let queue = queue.clone();
        open(cx, move |_, _| {
            div()
                .relative()
                .w(px(WIDTH))
                .h(px(HEIGHT))
                .child(queue.clone())
        })
    }

    fn close_button(from_bottom: f32) -> gpui::Point<gpui::Pixels> {
        let top = HEIGHT - GAP - CARD - from_bottom * (CARD + GAP);
        point(px(WIDTH - GAP - 22.0), px(top + 22.0))
    }

    fn leaving(
        queue: &Entity<ToastQueue>,
        cx: &mut gpui::VisualTestContext,
    ) -> Vec<bool> {
        queue.read_with(cx, |queue, _| {
            queue.entries.iter().map(|e| e.leaving).collect()
        })
    }

    #[gpui::test]
    fn a_docked_column_shows_three_toasts_newest_at_the_bottom(cx: &mut TestAppContext) {
        let queue = stacked(5, cx);
        let cx = show(&queue, cx);
        cx.simulate_click(close_button(2.0), Modifiers::none());
        assert_eq!(leaving(&queue, cx), [false, false, true, false, false]);
        cx.simulate_click(close_button(3.0), Modifiers::none());
        assert_eq!(leaving(&queue, cx), [false, false, true, false, false]);
    }

    #[gpui::test]
    fn the_close_button_fades_the_toast_and_the_queue_then_removes_it(cx: &mut TestAppContext) {
        let queue = stacked(1, cx);
        let cx = show(&queue, cx);
        cx.simulate_click(close_button(0.0), Modifiers::none());
        assert_eq!(leaving(&queue, cx), [true]);
        cx.executor().advance_clock(Duration::from_millis(250));
        cx.run_until_parked();
        assert!(queue.read_with(cx, |queue, _| queue.is_empty()));
    }

    #[gpui::test]
    fn dragging_a_toast_toward_the_sidebar_edge_dismisses_it(cx: &mut TestAppContext) {
        let queue = stacked(1, cx);
        let cx = show(&queue, cx);
        let start = point(px(150.0), px(HEIGHT - GAP - CARD / 2.0));
        cx.simulate_mouse_down(start, MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_move(
            start - point(px(20.0), px(0.0)),
            MouseButton::Left,
            Modifiers::none(),
        );
        assert_eq!(leaving(&queue, cx), [false]);
        cx.simulate_mouse_move(
            start - point(px(50.0), px(0.0)),
            MouseButton::Left,
            Modifiers::none(),
        );
        assert_eq!(leaving(&queue, cx), [true]);
    }

    fn entries(lifetimes: &[ToastLifetime]) -> Vec<Entry> {
        lifetimes
            .iter()
            .zip(0..)
            .map(|(&lifetime, id)| Entry {
                id: ToastId(id),
                key: None,
                kind: ToastKind::Info,
                title: None,
                message: "m".into(),
                lifetime,
                updates: 0,
                leaving: false,
                timer: None,
                due: None,
                left: None,
            })
            .collect()
    }

    #[test]
    fn pinned_toasts_are_always_kept_and_transient_ones_fill_the_rest_newest_first() {
        use ToastLifetime::{Auto, Pinned};
        type Case = (&'static [ToastLifetime], Option<usize>, &'static [u64]);
        const CASES: &[Case] = &[
            (&[Auto, Auto, Auto, Auto, Auto], Some(3), &[0, 1, 2]),
            (&[Auto, Pinned, Auto, Auto], Some(3), &[0, 1, 2]),
            (&[Auto, Auto, Pinned, Pinned, Auto], Some(3), &[0, 2, 3]),
            (
                &[Pinned, Pinned, Pinned, Pinned, Auto],
                Some(3),
                &[0, 1, 2, 3],
            ),
            (&[Auto, Auto, Auto, Auto, Auto], None, &[0, 1, 2, 3, 4]),
        ];
        for &(lifetimes, limit, want) in CASES {
            let held = entries(lifetimes);
            let got: Vec<u64> = visible(&held, limit)
                .iter()
                .map(|entry| entry.id.0)
                .collect();
            assert_eq!(got, want, "{lifetimes:?} {limit:?}");
        }
    }
}
