use gpui::{Bounds, Context, Entity, IntoElement, Pixels, Render, Styled as _, Window, canvas};
use stage::Page;

use crate::workspace::Workspace;

pub(crate) struct Hole(pub(crate) Entity<Workspace>, pub(crate) Page);

impl Render for Hole {
    fn render(
        &mut self,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let (workspace, page) = (self.0.clone(), self.1);
        let place = move |bounds: Bounds<Pixels>, window: &mut Window, cx: &mut gpui::App| {
            let seen = bounds.intersect(&window.content_mask().bounds);
            let place = (!seen.is_empty()).then_some((bounds, seen));
            workspace.update(cx, |workspace, cx| workspace.place(page, place, cx));
        };
        canvas(place, |_, (), _, _| {}).size_full()
    }
}
