use gpui::{
    Bounds, Context, Entity, EventEmitter, InteractiveElement as _, IntoElement, ParentElement,
    Pixels, Render, Styled, Window, canvas, div,
};
use layoutview::LayoutView;

use crate::panes::strip::frozen::frozen_layer::FrozenLayer;
use crate::shell::shell_view::compose::assembly::space::measured::Measured;

const STAGE_SELECTOR: &str = "workspace-stage";

pub(crate) struct Stage {
    layout: Entity<LayoutView>,
    frozen: Entity<FrozenLayer>,
    area: Option<Bounds<Pixels>>,
}

impl EventEmitter<Measured> for Stage {}

impl Stage {
    pub(crate) fn new(
        layout: Entity<LayoutView>,
        frozen: Entity<FrozenLayer>,
    ) -> Self {
        Self {
            layout,
            frozen,
            area: None,
        }
    }

    fn measured(
        &mut self,
        bounds: Bounds<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        if self.area != Some(bounds) {
            self.area = Some(bounds);
            cx.emit(Measured(bounds));
        }
    }
}

impl Render for Stage {
    fn render(
        &mut self,
        _window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let this = cx.entity();
        let measure = canvas(
            move |bounds, _, cx| {
                this.update(cx, |stage, cx| stage.measured(bounds, cx));
            },
            |_, (), _, _| {},
        );
        div()
            .relative()
            .flex_1()
            .size_full()
            .debug_selector(|| STAGE_SELECTOR.into())
            .child(self.layout.clone())
            .child(self.frozen.clone())
            .child(measure.absolute().inset_0().size_full())
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{AppContext as _, TestAppContext, px, size};

    use super::*;
    use crate::system::test_support::idle_source;

    #[gpui::test]
    fn the_stage_reports_its_area_when_it_changes(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap_or_else(|error| panic!("{error}")));
        let (stage, cx) = cx.add_window_view(|_, cx| {
            let layout = cx.new(|_| LayoutView::new(Rc::new(idle_source())));
            Stage::new(layout, cx.new(|_| FrozenLayer::default()))
        });
        let areas = Rc::new(RefCell::new(Vec::new()));
        let sink = Rc::clone(&areas);
        let record = move |_, Measured(bounds): &Measured, _: &mut gpui::App| {
            sink.borrow_mut().push(*bounds);
        };
        cx.update(|_, cx| cx.subscribe(&stage, record).detach());
        cx.simulate_resize(size(px(900.0), px(700.0)));
        cx.run_until_parked();
        cx.update(|window, cx| window.draw(cx).clear(cx));
        let measured = areas.borrow().last().copied().unwrap();
        assert!(measured.size.width > px(0.0), "{measured:?}");
        let count = areas.borrow().len();
        cx.update(|window, cx| window.draw(cx).clear(cx));
        assert_eq!(
            areas.borrow().len(),
            count,
            "an unchanged area is not reported again"
        );
    }
}
