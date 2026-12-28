use gpui::{
    AnyElement, App, AvailableSpace, Bounds, Context, Element, ElementId, Entity, Focusable as _,
    GlobalElementId, InspectorElementId, IntoElement, LayoutId, Pixels, Style, Window, relative,
    size,
};

use crate::frame::Frame;
use crate::frame::PaneWidth;
use crate::screen::body;
use crate::settings_view::{SettingsView, sink_to};

struct Fitted(Entity<SettingsView>);

impl SettingsView {
    pub(super) fn fitted(view: Entity<Self>) -> impl IntoElement + use<> {
        Fitted(view)
    }

    fn fit(
        &mut self,
        pane: Pixels,
        (window, cx): (&mut Window, &mut App),
    ) {
        let width = PaneWidth::of(pane);
        self.room = width.room(pane);
        let left = std::mem::replace(&mut self.width, width);
        if left.is_narrow() == width.is_narrow() {
            return;
        }
        let typed = Some(self.search.read(cx).text().to_owned());
        let typed = typed.filter(|_| !width.is_narrow()).unwrap_or_default();
        self.state.set_query(&typed);
        if width.is_narrow() && self.search.focus_handle(cx).is_focused(window) {
            window.focus(&self.focus, cx);
        }
    }

    fn content(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        self.ensure_fields(window, cx);
        let sink = sink_to(cx.entity());
        let frame = Frame {
            state: &self.state,
            sink: &sink,
            fields: &self.fields,
            records: self.records.as_ref(),
            focus: &self.focus,
            scroll: &self.scroll,
            lift: self.lift.as_ref(),
            width: self.width,
            room: self.room,
            search: &self.search,
            webviews: self.webviews.as_ref(),
        };
        body(&frame, (window, cx))
    }
}

impl Element for Fitted {
    type RequestLayoutState = ();
    type PrepaintState = AnyElement;

    fn id(&self) -> Option<ElementId> {
        None
    }

    fn source_location(&self) -> Option<&'static core::panic::Location<'static>> {
        None
    }

    fn request_layout(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        window: &mut Window,
        cx: &mut App,
    ) -> (LayoutId, ()) {
        let style = Style {
            size: size(relative(1.0).into(), relative(1.0).into()),
            ..Style::default()
        };
        (window.request_layout(style, [], cx), ())
    }

    fn prepaint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        bounds: Bounds<Pixels>,
        (): &mut (),
        window: &mut Window,
        cx: &mut App,
    ) -> AnyElement {
        let mut content = self.0.update(cx, |view, cx| {
            view.fit(bounds.size.width, (window, cx));
            view.content(window, cx)
        });
        let slot = bounds.size.map(AvailableSpace::Definite);
        content.layout_as_root(slot, window, cx);
        content.prepaint_at(bounds.origin, window, cx);
        content
    }

    fn paint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        _: Bounds<Pixels>,
        (): &mut (),
        content: &mut AnyElement,
        window: &mut Window,
        cx: &mut App,
    ) {
        content.paint(window, cx);
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{
        AppContext as _, Context, Entity, IntoElement, ParentElement as _, Render, Styled as _,
        TestAppContext, VisualTestContext, Window, div, px,
    };
    use settings::{PageId, default_schema};

    use crate::settings_view::{SettingsView, ViewConfig};
    use crate::test_support::{Harness, backend, inspect, open};

    fn resized(
        cx: &mut VisualTestContext,
        width: f32,
    ) {
        cx.simulate_resize(gpui::size(px(width), px(900.0)));
        cx.run_until_parked();
    }

    fn pages(
        harness: &Harness,
        cx: &mut VisualTestContext,
    ) -> usize {
        inspect(harness, cx, |view| view.state.visible_pages().len())
    }

    #[gpui::test]
    fn turning_narrow_under_the_search_hands_the_keyboard_to_the_rail(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        harness
            .view
            .update_in(cx, |view, window, cx| view.focus(window, cx));
        cx.run_until_parked();
        resized(cx, 500.0);
        cx.simulate_keystrokes("down");
        let page = inspect(&harness, cx, |view| {
            view.state.page().map(|page| page.id().to_string())
        });
        assert_eq!(page.as_deref(), Some("editor"));
    }

    #[gpui::test]
    fn a_search_filters_nothing_while_a_narrow_pane_hides_its_box(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        resized(cx, 900.0);
        let every = pages(&harness, cx);
        harness
            .view
            .update_in(cx, |view, window, cx| view.focus(window, cx));
        cx.simulate_input("scrollback");
        let found = pages(&harness, cx);
        assert!(found < every, "{found} of {every}");
        resized(cx, 500.0);
        assert_eq!(pages(&harness, cx), every);
        resized(cx, 900.0);
        assert_eq!(pages(&harness, cx), found);
    }

    struct Slim {
        view: Entity<SettingsView>,
        asked: usize,
    }

    impl Render for Slim {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div().w(px(500.0)).h(px(900.0)).child(self.view.clone())
        }
    }

    fn slim(
        window: &mut Window,
        cx: &mut Context<'_, Slim>,
    ) -> Slim {
        let backend = Rc::new(backend());
        let schema = default_schema().expect("the schema");
        let config = ViewConfig::new(
            schema,
            Rc::<settings::FakeBackend>::clone(&backend),
            backend,
        )
        .page(PageId::from("appearance"));
        let view = cx.new(|cx| SettingsView::new(config, window, cx));
        cx.observe(&view, |slim, _, _| slim.asked += 1).detach();
        Slim { view, asked: 0 }
    }

    #[gpui::test]
    fn a_narrow_pane_is_narrow_from_its_first_frame(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("the design system installs"));
        let (host, cx) = cx.add_window_view(slim);
        cx.run_until_parked();
        assert!(cx.debug_bounds("settings-search").is_none());
        let asked = host.read_with(cx, |slim, _| slim.asked);
        assert_eq!(asked, 0, "a second frame was needed");
    }
}
