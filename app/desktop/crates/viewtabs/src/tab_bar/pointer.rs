use gpui::{
    App, Context, Entity, MouseButton, MouseDownEvent, MouseMoveEvent, MouseUpEvent, Pixels, Point,
    Window,
};
use layout::Command;
use ui::Motion;

use crate::strip_facts::event::Event;
use crate::gesture::DragSession;
use crate::gesture::Press;
use crate::gesture::Settle;
use crate::gesture::StripDrag;
use crate::strip_facts::strip_metrics::BODY_TOP;
use crate::tab_bar::TabBar;

pub(crate) fn follow_pointer(
    bar: &Entity<TabBar>,
    window: &mut Window,
    cx: &App,
) {
    let state = bar.read(cx);
    if state.press.is_none() && state.drag.is_none() {
        return;
    }
    let bar = bar.clone();
    window.on_mouse_event(move |event: &MouseMoveEvent, phase, window, cx| {
        phase
            .bubble()
            .then(|| bar.update(cx, |bar, cx| bar.moved(event, window, cx)));
    });
}

impl TabBar {
    pub(crate) fn pressed(
        &mut self,
        (index, member): (usize, Option<usize>),
        event: &MouseDownEvent,
        cx: &mut Context<'_, Self>,
    ) {
        if event.button != MouseButton::Left {
            return;
        }
        self.press = Some(Press {
            index,
            member,
            origin: event.position,
        });
        cx.notify();
    }

    pub(crate) fn moved(
        &mut self,
        event: &MouseMoveEvent,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if event.pressed_button != Some(MouseButton::Left) {
            self.cancel_press(cx);
            return;
        }
        if self.drag.is_some() {
            self.drag_to(event.position, cx);
            return;
        }
        let Some(press) = self
            .press
            .filter(|press| press.has_moved_past_threshold(event.position))
        else {
            return;
        };
        self.begin_drag(press, event.position, cx);
    }

    pub(crate) fn released(
        &mut self,
        event: &MouseUpEvent,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let press = self.press.take();
        self.incoming = None;
        self.gap = None;
        let Some(drag) = self.drag.take() else {
            self.activate(press, cx);
            return;
        };
        self.settle_into_slot(&drag, cx);
        cx.notify();
        if let Some(dropped) = dropped_out(&drag, event.position) {
            cx.emit(dropped);
            return;
        }
        if let Some(command) = drag.engine.drop() {
            cx.emit(Event::Apply(vec![command]));
        }
    }

    fn drag_to(
        &mut self,
        position: Point<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = ((self.clock)(), Motion::of(cx));
        let x = self.content_x(position);
        let crossing = self.crossing(position);
        let moves = crossing.is_some() || self.moves_the_held_tab(position);
        let Some(drag) = &mut self.drag else {
            return;
        };
        let target = drag.engine.target();
        drag.aim(x);
        drag.follow(position, now, motion);
        if moves || drag.engine.target() != target {
            cx.notify();
        }
        if let Some(crossing) = crossing {
            cx.emit(crossing);
        }
    }

    fn crossing(
        &mut self,
        position: Point<Pixels>,
    ) -> Option<Event> {
        let outside = self.detaches(position);
        let drag = self.drag.as_mut()?;
        let tab = drag.engine.tab()?;
        if outside {
            drag.out = true;
            return Some(Event::DragOut { tab, position });
        }
        std::mem::take(&mut drag.out).then_some(Event::DragCancel)
    }

    fn activate(
        &mut self,
        press: Option<Press>,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((tab, member)) =
            press.and_then(|press| Some((self.tabs.get(press.index)?, press.member)))
        else {
            return;
        };
        let activate = Command::ActivateTab { tab: tab.id };
        let focus = member
            .filter(|_| tab.members.len() > 1)
            .and_then(|member| tab.members.get(member))
            .map(|member| Command::FocusPane {
                pane: member.pane.clone(),
            });
        cx.emit(Event::Apply([activate].into_iter().chain(focus).collect()));
    }

    pub(crate) fn content_x(
        &self,
        position: Point<Pixels>,
    ) -> f32 {
        let scrolled = self.scroll.offset().x;
        f32::from(position.x - self.strip_left() - scrolled)
    }

    fn cancel_press(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let drag = self.drag.take();
        if self.press.take().is_some() || drag.is_some() {
            cx.notify();
        }
        if drag.is_some_and(|drag| drag.out) {
            cx.emit(Event::DragCancel);
        }
    }

    fn begin_drag(
        &mut self,
        press: Press,
        position: Point<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        let ids = self.tabs.iter().map(|tab| tab.id).collect();
        let spans = self.slot_spans();
        let x = self.content_x(press.origin);
        let among = self.reorder_range(press.index);
        let Some(engine) = StripDrag::begin(ids, spans, press.index, x) else {
            return;
        };
        let engine = engine.among(among);
        let grab_y = f32::from(press.origin.y - self.row.origin.y) - BODY_TOP;
        self.drag = Some(DragSession::new(engine, position, grab_y, self.tabs.len()));
        self.drag_to(position, cx);
        cx.notify();
    }

    fn settle_into_slot(
        &mut self,
        drag: &DragSession,
        cx: &Context<'_, Self>,
    ) {
        let Some(tab) = drag.engine.tab() else {
            return;
        };
        let slot = self
            .slot_spans()
            .get(drag.engine.target())
            .map_or(0.0, |span| span.x);
        let from = self.held_x(drag) - slot;
        self.settle = Some(Settle::new(tab, from, (self.clock)(), Motion::of(cx)));
    }
}

fn dropped_out(
    drag: &DragSession,
    position: Point<Pixels>,
) -> Option<Event> {
    let tab = drag.engine.tab().filter(|_| drag.out)?;
    Some(Event::DropOut { tab, position })
}

#[cfg(test)]
#[path = "pointer_test.rs"]
mod tests;
