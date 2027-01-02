use gpui::{
    AnyElement, BoxShadow, Context, Div, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, div, point, px,
};
use ui::{Icon, IconName, PartRole};

use crate::look::Look;
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::view::View;
use crate::view::draw::finder::growing::Growing;

const TOP: f32 = 4.0;
pub(crate) const FIELD: f32 = 52.0;
const FIELD_LINE: f32 = 20.0;
const FIELD_ROOM: f32 = 8.0;
const SIDE: f32 = 12.0;
const EDGE: f32 = 8.0;
const GLASS: f32 = 20.0;
const CROSS: f32 = 16.0;
const FINGER: f32 = 44.0;
const SMALLEST: f32 = 0.92;
const FALL: f32 = 16.0;
const SHADE: f32 = 0.63;
const SHADE_TOP: f32 = 10.0;
const SHADE_BLUR: f32 = 26.0;
const SHADE_SPREAD: f32 = -20.0;

impl View {
    pub(super) fn search_field(
        &self,
        (look, shown): (&Look, f32),
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let size = (1.0 - SMALLEST).mul_add(shown, SMALLEST);
        let field = div()
            .relative()
            .flex_1()
            .min_w_0()
            .child(Growing::new(self.finder.field.clone(), size));
        let text = self.finder.field.read(cx).text().to_owned();
        let field_sight = Sight::new(
            "Search threads",
            PartRole::Search,
            Thing::Other("search".to_owned()),
        )
        .valued(Some(text).filter(|text| !text.is_empty()));
        let high = height(look.scale);
        let wide = self.width() - 2.0 * SIDE;
        let glass = Icon::new(IconName::MagnifyingGlass)
            .size(px(GLASS * size))
            .color(look.quiet());
        let field = swelling((wide, high), (size, shown))
            .bg(look.raised())
            .child(glass)
            .child(self.sights.note(field, field_sight))
            .child(self.search_end((look, size), cx));
        div()
            .relative()
            .flex_none()
            .h(px(high))
            .mx(px(SIDE))
            .child(field)
            .into_any_element()
    }

    fn search_end(
        &self,
        (look, size): (&Look, f32),
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let label = match self.finder.field.read(cx).text() {
            "" => "Cancel",
            _ => "Clear",
        };
        let cross = div()
            .id("shut")
            .relative()
            .size(px(FINGER * size))
            .flex()
            .flex_none()
            .items_center()
            .justify_center()
            .on_click(cx.listener(|view, _, _, cx| view.clear_or_shut(cx)))
            .child(
                Icon::new(IconName::X)
                    .size(px(CROSS * size))
                    .color(look.quiet()),
            );
        let sight = Sight::button(label, Thing::Other("search-end".to_owned()));
        self.sights.note(cross, sight).into_any_element()
    }
}

pub(super) fn height(scale: f32) -> f32 {
    FIELD.max(FIELD_LINE.mul_add(scale, FIELD_ROOM))
}

fn swelling(
    (wide, high): (f32, f32),
    (size, shown): (f32, f32),
) -> Div {
    let less = (1.0 - size) / 2.0;
    div()
        .absolute()
        .left(px(wide * less))
        .top(px(high * less - FALL * (1.0 - shown)))
        .w(px(wide * size))
        .h(px(high * size))
        .flex()
        .items_center()
        .pl(px((SIDE + TOP) * size))
        .gap(px(EDGE * size))
        .rounded_full()
        .shadow(vec![soft(size)])
}

fn soft(size: f32) -> BoxShadow {
    BoxShadow {
        color: gpui::black().opacity(SHADE),
        offset: point(px(0.0), px(SHADE_TOP * size)),
        blur_radius: px(SHADE_BLUR * size),
        spread_radius: px(SHADE_SPREAD * size),
        inset: false,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, point, px};
    use stage::Gesture;
    use ui::{Surface, Theme};

    use crate::test_support::screen::{Screen, WIDTH};

    fn field(screen: &mut Screen<'_>) -> ([f32; 3], f32) {
        let scale = screen.cx.update(|window, _| window.scale_factor());
        let quads = screen.cx.update(|window, _| window.painted_quads());
        let card = |window: &mut gpui::Window, cx: &mut gpui::App| {
            Theme::of(window, cx).palette(Surface::Ground).card()
        };
        let card = screen.cx.update(card);
        let is_card = |fill: gpui::Hsla| gpui::Hsla { a: 1.0, ..fill } == card;
        let mut cards = quads.into_iter();
        let found = cards.find(|quad| quad.background.as_solid().is_some_and(is_card));
        let frame = found.expect("the field").bounds;
        let sides = [frame.size.width, frame.size.height, frame.center().x];
        let top = frame.top().as_f32() / scale;
        (sides.map(|one| one.as_f32() / scale), top)
    }

    #[gpui::test]
    fn the_field_comes_down_and_grows_with_the_pull(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.view.update(screen.cx, |view, cx| {
            view.begin(Gesture::Search, cx);
            view.follow(point(px(0.0), px(105.0)), cx);
        });
        screen.draw();
        let shown = screen.view.read_with(screen.cx, |view, _| {
            view.finder.slide.position(view.clock.now())
        });
        assert!((0.3..0.7).contains(&shown), "{shown}");
        let size = 0.92 + 0.08 * shown;
        let (wide, high) = (WIDTH - 24.0, 52.0);
        let ([width, height, middle], top) = field(&mut screen);
        assert!((width - wide * size).abs() < 1.0, "{width}");
        assert!((height - high * size).abs() < 1.0, "{height}");
        assert!((middle - WIDTH / 2.0).abs() < 1.0, "{middle}");
        let above = 16.0 * (1.0 - shown) - high * (1.0 - size) / 2.0;
        assert!((top - (4.0 - above)).abs() < 1.0, "{top}");
        screen.pull_search();
        let rests = ([wide, high, WIDTH / 2.0], 4.0);
        assert_eq!(field(&mut screen), rests);
    }
}
