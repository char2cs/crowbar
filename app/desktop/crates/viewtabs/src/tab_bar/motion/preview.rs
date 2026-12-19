use std::time::Instant;

use gpui::{
    AnyElement, InteractiveElement as _, IntoElement as _, ParentElement as _, Pixels, Point,
    Styled as _, div, px,
};
use protocol::PaneId;
use ui::{Float, Motion, Portal, layer};

use crate::gesture::DragSession;
use crate::strip_facts::span::Span;
use crate::strip_facts::strip_metrics::{BODY_INSET, body_width, slot_width};
use crate::tab::{MemberView, ShellLook, TabShell};
use crate::tab_bar::TabBar;

const PREVIEW: &str = "tab-preview";
const GHOST: &str = "tab-ghost";

impl TabBar {
    #[must_use]
    pub fn preview(
        &self,
        pane: &PaneId,
    ) -> Option<AnyElement> {
        let tab = self
            .tabs
            .iter()
            .find(|tab| tab.members.iter().any(|member| &member.pane == pane))?;
        let member = self.member(pane)?.clone();
        let width = body_width(slot_width(self.tabs.len() + 1, self.strip_width()));
        let held = self.held_offset();
        let lift = f32::from(u8::from(held.is_none()));
        let look = (self.resting_look(tab.id), width);
        let shell = carried(PREVIEW, vec![member], look).lifted(lift);
        let (dx, dy) = held.unwrap_or_default();
        let preview = div()
            .debug_selector(|| PREVIEW.into())
            .relative()
            .left(px(dx))
            .top(px(dy))
            .child(shell);
        Some(preview.into_any_element())
    }

    pub(crate) fn member(
        &self,
        pane: &PaneId,
    ) -> Option<&MemberView> {
        self.tabs
            .iter()
            .flat_map(|tab| &tab.members)
            .find(|member| &member.pane == pane)
    }

    pub(crate) fn ghost(
        &self,
        at: (Instant, Motion),
    ) -> Option<AnyElement> {
        let drag = self.drag.as_ref()?;
        let tab = self
            .tabs
            .iter()
            .find(|tab| Some(tab.id) == drag.engine.tab())?;
        let (body, top) = self.held_body(drag);
        let (members, look) = (tab.members.clone(), self.resting_look(tab.id));
        let pinned = tab.pinned;
        let merged = (!drag.out).then(|| self.merge_of(tab.id, at));
        let (ground, depth) = (drag.ground(), drag.depth());
        let place = (body.x, top);
        let build = move || {
            let mut shell = carried(GHOST, members.clone(), (look, body.width)).lifted(ground);
            shell.merged = merged.unwrap_or_default();
            shell.depth = depth;
            shell.pinned = pinned;
            placed(shell, place)
        };
        let ghost = floated_once_out(drag, build);
        Some(div().absolute().inset_0().child(ghost).into_any_element())
    }

    pub(crate) fn held_body(
        &self,
        drag: &DragSession,
    ) -> (Span, f32) {
        let strip = f32::from(self.strip_left() - self.row.origin.x);
        let pointer_y = f32::from(drag.pointer.y - self.row.origin.y);
        let (x, top) = drag.place((self.content_x(drag.pointer), pointer_y));
        let body = Span {
            x: x + f32::from(self.scroll.offset().x) + strip + BODY_INSET,
            width: body_width(slot_width(self.tabs.len(), self.strip_width())),
        };
        (body, top)
    }

    pub(crate) fn held_x(
        &self,
        drag: &DragSession,
    ) -> f32 {
        drag.engine.ghost_x(self.content_x(drag.pointer))
    }

    pub(crate) fn moves_the_held_tab(
        &self,
        to: Point<Pixels>,
    ) -> bool {
        let Some(drag) = &self.drag else {
            return false;
        };
        let along = drag.engine.ghost_x(self.content_x(to)) - self.held_x(drag);
        along.abs() > f32::EPSILON || self.edge_step(to).abs() > f32::EPSILON
    }
}

fn floated_once_out(
    drag: &DragSession,
    build: impl Fn() -> gpui::Div + 'static,
) -> AnyElement {
    if !drag.out {
        return build().into_any_element();
    }
    Portal::here(GHOST, move |_, _| build())
        .priority(layer::TOOLTIP)
        .float(Float::Drag)
        .into_any_element()
}

fn carried(
    id: &'static str,
    members: Vec<MemberView>,
    (look, width): (ShellLook, f32),
) -> TabShell {
    TabShell {
        id: id.into(),
        members,
        look,
        width,
        hover: 1.0,
        merged: (0.0, 0.0),
        depth: None,
        lift: 0.0,
        on_close: None,
        on_member_press: None,
        pinned: false,
    }
}

fn placed(
    shell: TabShell,
    (left, top): (f32, f32),
) -> gpui::Div {
    div()
        .debug_selector(|| GHOST.into())
        .absolute()
        .left(px(left))
        .top(px(top))
        .child(shell)
}

#[cfg(test)]
#[path = "preview_test.rs"]
mod tests;
