use std::rc::Rc;

use gpui::{
    AnyElement, Context, Entity, IntoElement, ParentElement, Render, Styled, Window, div, px,
};
use viewtabs::TabBar;

use crate::daemon::backend::ProjectsFailed;
use crate::shell::shell_view::compose::assembly::space::stage::Stage;

const LANDING_PADDING: f32 = 24.0;

type ProjectsFailing = Rc<dyn Fn() -> bool>;

pub(crate) struct Workspace {
    tabs: Entity<TabBar>,
    stage: Entity<Stage>,
    landing: Entity<ProjectsFailed>,
    failing: ProjectsFailing,
}

impl Workspace {
    pub(crate) fn new(
        (tabs, stage): (Entity<TabBar>, Entity<Stage>),
        landing: Entity<ProjectsFailed>,
        failing: ProjectsFailing,
    ) -> Self {
        Self {
            tabs,
            stage,
            landing,
            failing,
        }
    }

    fn landing(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        if !(self.failing)() {
            return None;
        }
        let landing = self.landing.clone();
        if !self.tabs.read(cx).has_tabs() {
            return Some(div().absolute().inset_0().child(landing).into_any_element());
        }
        let below = div().relative().flex_1().py(px(LANDING_PADDING));
        Some(below.child(landing).into_any_element())
    }
}

impl Render for Workspace {
    fn render(
        &mut self,
        _window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let landing = self.landing(cx);
        let replaced = landing.is_some() && !self.tabs.read(cx).has_tabs();
        let stage = (!replaced).then(|| self.stage.clone());
        div()
            .size_full()
            .flex()
            .flex_col()
            .child(self.tabs.clone())
            .child(
                div()
                    .flex_1()
                    .relative()
                    .flex()
                    .flex_col()
                    .children(stage)
                    .children(landing),
            )
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{AppContext as _, TestAppContext};
    use layout::TabId;
    use layoutview::LayoutView;

    use super::*;
    use crate::panes::strip::frozen::frozen_layer::FrozenLayer;
    use crate::system::test_support::idle_source;

    #[gpui::test]
    fn the_landing_that_covers_an_empty_workspace_replaces_the_stage(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap_or_else(|error| panic!("{error}")));
        let (_, cx) = cx.add_window_view(|_, cx| {
            let layout = cx.new(|_| LayoutView::new(std::rc::Rc::new(idle_source())));
            let tabs = cx.new(|_| TabBar::new(|| TabId(1)));
            let landing = cx.new(|_| ProjectsFailed::new(Rc::new(|| {})));
            let frozen = cx.new(|_| FrozenLayer::default());
            let stage = cx.new(|_| Stage::new(layout, frozen));
            Workspace::new((tabs, stage), landing, Rc::new(|| true))
        });
        cx.run_until_parked();
        assert_eq!(cx.debug_bounds("workspace-stage"), None, "replaced");
    }
}
