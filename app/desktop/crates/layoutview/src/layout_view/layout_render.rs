use std::time::Instant;

use gpui::{
    AnyElement, App, Context, Div, ExternalPaths, InteractiveElement, IntoElement, MouseButton,
    MouseDownEvent, ParentElement, Render, Styled, Window, canvas, div, px,
};
use layout::{Axis, DragSubject, Sash as ModelSash};
use protocol::PaneId;
use ui::{Button, DraggedRow, Motion, Portal, Sash, SashDrag, Surface, Theme};

use crate::empty_stage::EmptyStage;
use crate::geometry::pane_frame::PaneFrame;
use crate::layout_event::LayoutEvent;
use crate::layout_view::LayoutView;
use crate::layout_view::drag::drop_preview::drop_preview;
use crate::layout_view::hover_source::HoverSource;
use crate::layout_view::pane::pane_cell::pane_box;
use crate::layout_view::pane::pane_handle::PaneHandle;

impl Render for LayoutView {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        self.ide.step((now, motion));
        let busy = self.rings.is_running(now, motion)
            || self.handles.is_running(now, motion)
            || self.reveals.is_running(now, motion)
            || self.drop.is_running(now, motion)
            || self.ide.is_running();
        if busy {
            window.request_animation_frame();
        }
        self.announce_hole(window, cx);
        self.announce_frame(window, cx);
        let view = cx.entity();
        div()
            .id("layout-view")
            .relative()
            .size_full()
            .child(
                canvas(
                    move |bounds, window, cx: &mut App| {
                        view.update(cx, |this, cx| this.measured(bounds, window, cx));
                    },
                    |_, (), _, _| {},
                )
                .absolute()
                .size_full(),
            )
            .children(self.empty_stage(window, cx))
            .children(self.pane_cells(window, cx))
            .children(self.sashes(cx))
            .children(self.drop_layer(window, cx))
            .on_drag_move::<DragSubject>(cx.listener(Self::drag_over))
            .on_drag_move::<DraggedRow>(cx.listener(Self::row_over))
            .on_drag_move::<SashDrag>(cx.listener(Self::sash_moved))
            .on_drop::<DragSubject>(cx.listener(Self::dropped))
            .on_drop::<ExternalPaths>(cx.listener(Self::paths_dropped))
            .on_mouse_up(MouseButton::Left, cx.listener(Self::row_released))
            .on_mouse_up_out(MouseButton::Left, cx.listener(Self::released))
    }
}

impl LayoutView {
    pub fn set_empty_stage(
        &mut self,
        empty: EmptyStage,
        cx: &mut Context<'_, Self>,
    ) {
        self.empty = empty;
        cx.notify();
    }

    fn announce_hole(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let hole = self.handle_hole(cx);
        if hole == self.announced_hole {
            return;
        }
        self.announced_hole = hole;
        cx.defer_in(window, |_, _, cx| cx.emit(LayoutEvent::Hovered));
    }

    fn announce_frame(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.ide.is_still() && self.ide.announced.is_none() {
            return;
        }
        let holes = self.holes(self.local());
        let changed = self.ide.announced.as_ref() != Some(&holes);
        self.ide.announced = (!self.ide.is_still()).then_some(holes);
        if changed {
            cx.defer_in(window, |_, _, cx| cx.emit(LayoutEvent::Framed));
        }
    }

    fn empty_stage(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        if self.tab.is_some() {
            return None;
        }
        let local = self.local();
        let frame = PaneFrame::new(local, local, self.chrome);
        let offered = self.empty == EmptyStage::NewThread;
        let button = offered.then(|| new_thread_button(cx));
        let palette = &Theme::of(window, cx).palette(Surface::Window);
        let stage = pane_box(&frame, local, palette)
            .flex()
            .items_center()
            .justify_center()
            .children(button)
            .debug_selector(|| "empty-stage".into());
        Some(stage.into_any_element())
    }

    pub(crate) fn handle_for(
        &self,
        pane: &PaneId,
        (now, motion): (Instant, Motion),
        cx: &mut Context<'_, Self>,
    ) -> Option<PaneHandle> {
        let opacity = self.handles.opacity(pane, now, motion);
        let tab = self.tab.as_ref().filter(|tab| tab.group_count() > 1)?;
        if opacity <= 0.0 {
            return None;
        }
        let top = tab.group_of(pane)?.top()?;
        let on_close = (!tab.is_pinned()).then(|| Self::close_action(top, cx));
        Some(PaneHandle {
            pane: top.clone(),
            source: std::rc::Rc::clone(&self.source),
            opacity,
            reveal: self.reveals.opacity(pane, now, motion),
            on_detach: Self::detach_action(top, cx),
            on_close,
            on_hover: [
                Self::leave_action((HoverSource::Handle, pane), cx),
                Self::enter_action((HoverSource::Handle, pane), cx),
            ],
        })
    }

    fn sashes(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let Some(tab) = &self.tab else {
            return Vec::new();
        };
        tab.sashes(self.local())
            .into_iter()
            .enumerate()
            .map(|(index, sash)| Self::sash_element(index, &sash, cx))
            .collect()
    }

    fn sash_element(
        index: usize,
        sash: &ModelSash,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let rect = sash.rect;
        let axis = ui_axis(sash.axis);
        let grabbed = sash.clone();
        div()
            .id(("sash", index))
            .absolute()
            .left(px(rect.x))
            .top(px(rect.y))
            .w(px(rect.width))
            .h(px(rect.height))
            .on_mouse_down(
                MouseButton::Left,
                cx.listener(move |this, event: &MouseDownEvent, _, cx| {
                    this.grab_sash(&grabbed, event, cx);
                }),
            )
            .child(Sash::new(("sash-bar", index), axis).on(Surface::Window))
            .into_any_element()
    }

    fn drop_layer(
        &self,
        window: &Window,
        cx: &App,
    ) -> Option<AnyElement> {
        let rect = self.drop.preview(self.clock.now(), Motion::of(cx))?;
        let accent = Theme::of(window, cx).palette(Surface::Window).pane_accent();
        let preview = Portal::here("drop-preview", move |_, _| {
            ui::Shaped::seen(drop_preview(rect, accent), ui::radius::LG)
        })
        .float(ui::Float::Drag);
        Some(div().absolute().inset_0().child(preview).into_any_element())
    }
}

fn new_thread_button(cx: &mut Context<'_, LayoutView>) -> Div {
    let pressed = cx.listener(|_, _, _, cx| cx.emit(LayoutEvent::NewThread));
    let button = Button::new("empty-new-thread", "New thread").on_click(pressed);
    div()
        .debug_selector(|| "empty-new-thread".into())
        .child(button)
}

fn ui_axis(axis: Axis) -> ui::Axis {
    match axis {
        Axis::Horizontal => ui::Axis::Horizontal,
        Axis::Vertical => ui::Axis::Vertical,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext};
    use layout::Axis;

    use super::*;
    use crate::test_support::{layout_of, open};

    #[gpui::test]
    fn an_empty_stage_draws_a_pane_and_a_button_only_when_offered(cx: &mut TestAppContext) {
        let empty = open(cx, &layout::Layout::default());
        let (view, opened, cx) = (empty.view, empty.opened, empty.cx);
        cx.run_until_parked();
        let pane = cx
            .debug_bounds("empty-stage")
            .expect("a pane to compose in");
        let bounds = view.read_with(cx, |view, _| view.bounds);
        assert!(pane.size.width > bounds.size.width / 2.0, "{pane:?}");
        assert_eq!(cx.debug_bounds("empty-new-thread"), None, "bare");
        view.update(cx, |view, cx| {
            view.set_empty_stage(EmptyStage::NewThread, cx);
        });
        cx.run_until_parked();
        let button = cx.debug_bounds("empty-new-thread").expect("a button");
        cx.simulate_click(button.center(), Modifiers::none());
        assert_eq!(*opened.borrow(), [LayoutEvent::NewThread]);
        let populated = open(cx, &layout_of("a", &[]));
        let cx = populated.cx;
        cx.run_until_parked();
        assert_eq!(cx.debug_bounds("empty-stage"), None, "a tab is open");
    }

    #[gpui::test]
    fn the_pane_ends_where_the_content_ends_at_a_half_pixel_width(cx: &mut TestAppContext) {
        let empty = open(cx, &layout::Layout::default());
        let cx = empty.cx;
        cx.simulate_resize(gpui::size(px(900.5), px(600.0)));
        cx.run_until_parked();
        let pane = cx.debug_bounds("empty-stage").expect("a pane");
        assert_eq!(pane.right(), px(900.5));
    }

    #[test]
    fn model_axes_map_to_the_matching_sash_axes() {
        assert_eq!(
            ui_axis(Axis::Horizontal),
            ui::Axis::Horizontal,
            "side by side"
        );
        assert_eq!(ui_axis(Axis::Vertical), ui::Axis::Vertical, "stacked");
    }
}
