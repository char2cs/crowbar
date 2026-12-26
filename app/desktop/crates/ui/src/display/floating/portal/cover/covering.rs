use gpui::{
    AnyElement, App, Bounds, Element, ElementId, Entity, EntityId, GlobalElementId,
    InspectorElementId, IntoElement, LayoutId, Pixels, WeakEntity, Window,
};

use crate::display::floating::portal::cover::Cover;
use crate::display::floating::portal::cover::opening::Opening;
use crate::display::floating::portal::cover::painting::Painting;
use crate::display::floating::portal::float::Float;
use crate::display::floating::portal::layer::Layer;
use crate::display::floating::portal::slot::keyed;
use crate::foundation::opaque_debug;

pub(crate) fn covering(
    opening: Opening,
    layer: &Layer,
    window: &mut Window,
    cx: &mut App,
) -> AnyElement {
    let Opening(id, float, away) = opening;
    let cover = Cover::of(window, cx);
    let held = cover.downgrade();
    let release = move |slot, cx: &mut App| close(&held, slot, cx);
    let key = keyed((id.clone(), "cover"), release, (window, cx));
    cover.update(cx, |cover, cx| cover.open(key, (float, away), cx));
    window.with_element_namespace(id, |window| {
        let content = layer.inline(window, cx);
        Covering::new((key, cover), content).into_any_element()
    })
}

pub(crate) fn claim_typing(
    field: EntityId,
    window: &mut Window,
    cx: &mut App,
) {
    let cover = Cover::of(window, cx);
    let held = cover.downgrade();
    let release = move |slot, cx: &mut App| close(&held, slot, cx);
    let id = ElementId::NamedInteger("ui-typing".into(), field.as_u64());
    let slot = keyed(id, release, (window, cx));
    cover.update(cx, |cover, cx| cover.open(slot, (Float::Typing, None), cx));
}

fn close(
    cover: &WeakEntity<Cover>,
    slot: EntityId,
    cx: &mut App,
) {
    if let Err(error) = cover.update(cx, |cover, cx| cover.close(slot, cx)) {
        tracing::debug!(%error, "the window of an overlay closed first");
    }
}

struct Covering {
    slot: EntityId,
    cover: Entity<Cover>,
    child: AnyElement,
}

impl Covering {
    fn new(
        (slot, cover): (EntityId, Entity<Cover>),
        child: impl IntoElement,
    ) -> Self {
        Self {
            slot,
            cover,
            child: child.into_any_element(),
        }
    }
}

opaque_debug!(Covering);

impl Element for Covering {
    type RequestLayoutState = ();
    type PrepaintState = ();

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
    ) -> (LayoutId, Self::RequestLayoutState) {
        Painting::enter(self.slot, cx);
        let layout = self.child.request_layout(window, cx);
        Painting::leave(cx);
        let (slot, cover) = (self.slot, self.cover.clone());
        window.defer(cx, move |_, cx| {
            let cards = Painting::take(slot, cx);
            cover.update(cx, |cover, cx| cover.painted(slot, cards, cx));
        });
        (layout, ())
    }

    fn prepaint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        _: Bounds<Pixels>,
        (): &mut Self::RequestLayoutState,
        window: &mut Window,
        cx: &mut App,
    ) -> Self::PrepaintState {
        Painting::resume(self.slot, cx);
        self.child.prepaint(window, cx);
        Painting::leave(cx);
    }

    fn paint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        _: Bounds<Pixels>,
        (): &mut Self::RequestLayoutState,
        (): &mut Self::PrepaintState,
        window: &mut Window,
        cx: &mut App,
    ) {
        self.child.paint(window, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{
        AnyView, AppContext as _, Context, Entity, Focusable, IntoElement, ParentElement as _,
        Render, Styled as _, TestAppContext, VisualTestContext, Window, div, px,
    };

    use crate::testing::test_support::floats::{covered, floated};
    use crate::testing::test_support::probe::{open, settle};
    use crate::{Cover, Float, Portal};

    #[gpui::test]
    fn a_popover_covers_where_its_card_is_painted(cx: &mut TestAppContext) {
        let popover = || {
            Portal::here("p", |_, _| crate::Shaped::solid(floated(), px(0.0))).float(Float::Popover)
        };
        let window = open(cx, move |_, _| {
            div().pl(px(20.0)).pt(px(30.0)).child(popover())
        });
        let painted = window.debug_bounds("floated");
        assert_eq!(covered(window).first().copied(), painted);
    }

    type Step = fn(&mut VisualTestContext);

    struct Held(AnyView);

    impl Render for Held {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            self.0.clone()
        }
    }

    fn into_a_line(window: &mut VisualTestContext) {
        let input = window.update(|_, cx| crate::TextInput::build("", cx));
        shown_and_focused(window, &input);
    }

    fn into_an_area(window: &mut VisualTestContext) {
        let area = window.update(|_, cx| cx.new(|cx| crate::TextArea::new("", cx)));
        shown_and_focused(window, &area);
    }

    fn shown_and_focused<V: Render + Focusable>(
        window: &mut VisualTestContext,
        field: &Entity<V>,
    ) {
        window.update(|window, cx| {
            let view = AnyView::from(field.clone());
            window.replace_root(cx, |_, _| Held(view));
            window.focus(&field.focus_handle(cx), cx);
        });
        settle(window);
    }

    fn blurred(window: &mut VisualTestContext) {
        window.update(Window::blur);
    }

    fn pressed_into_a_page(window: &mut VisualTestContext) {
        window.update(Cover::press_outside);
        window.update(Window::blur);
    }

    fn claims(window: &mut VisualTestContext) -> (bool, bool) {
        window.update(|window, cx| {
            let cover = Cover::of(window, cx);
            let cover = cover.read(cx);
            (cover.typing(), cover.whole())
        })
    }

    fn claim_then_release(
        cx: &mut TestAppContext,
        focus: Step,
        leave: Step,
    ) -> [(bool, bool); 2] {
        let window = open(cx, |_, _| div());
        focus(window);
        let held = claims(window);
        leave(window);
        settle(window);
        [held, claims(window)]
    }

    #[gpui::test]
    fn a_focused_text_field_claims_the_keyboard_until_it_blurs_or_a_page_is_pressed(
        cx: &mut TestAppContext
    ) {
        let cases: [(&str, Step, Step); 4] = [
            ("line, blur", into_a_line, blurred),
            ("line, page", into_a_line, pressed_into_a_page),
            ("area, blur", into_an_area, blurred),
            ("area, page", into_an_area, pressed_into_a_page),
        ];
        for (name, focus, leave) in cases {
            let seen = claim_then_release(cx, focus, leave);
            assert_eq!(seen, [(true, false), (false, false)], "{name}");
        }
    }
}
