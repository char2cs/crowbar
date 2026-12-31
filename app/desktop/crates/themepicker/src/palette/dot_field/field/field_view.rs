use std::sync::Arc;
use std::time::Instant;

use gpui::prelude::FluentBuilder as _;
use gpui::{
    App, Bounds, BoxShadow, Context, Div, FontWeight, InteractiveElement as _, IntoElement,
    MouseButton, MouseUpEvent, ParentElement as _, Pixels, RenderImage, Stateful, Styled as _,
    Window, canvas, div, point, px, white,
};
use gradient::{Harmony, Rgb};
use ui::{Appearance, ClickTarget as _, Motion, radius, text_size};

use crate::knob::knob_button::drag_probe;
use crate::palette::dot_field::bar::action_bar::action_bar;
use crate::palette::dot_field::bar::scheme_bar::scheme_bar;
use crate::palette::dot_field::field::field_ground::FieldGround;
use crate::palette::look::{DOT_RING, FIELD_FILL, FIELD_SIDE, Look, blit, color_of};
use crate::theme_picker::ThemePicker;

const PRIMARY: DotSize = [38.0, 6.0];
const OTHER: DotSize = [20.0, 3.0];
const RING: f32 = 2.0;

type DotSize = [f32; 2];

impl ThemePicker {
    pub(crate) fn field_view(
        &mut self,
        look: &Look,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Stateful<Div> {
        let ground = FieldGround::image(look, (window, cx));
        let probe = drag_probe(
            cx.entity().downgrade(),
            |picker: &mut Self, bounds| picker.field.origin = bounds.origin,
            Self::drag_dot,
        );
        let colors = self.edit.theme().color_count();
        surface(look, cx)
            .child(sheet(ground))
            .child(probe)
            .when(colors == 0, |field| field.child(hint()))
            .child(scheme_bar(cx))
            .child(action_bar(colors, cx))
            .children(dots(self, look, cx))
    }
}

fn surface(
    look: &Look,
    cx: &mut Context<'_, ThemePicker>,
) -> Stateful<Div> {
    let press = cx.listener(|picker: &mut ThemePicker, _, _, _| picker.press_field());
    let release = cx.listener(|picker: &mut ThemePicker, event: &MouseUpEvent, _, cx| {
        picker.release_field(event.position, cx);
    });
    let leave = cx.listener(|picker: &mut ThemePicker, _, _, cx| picker.let_go(cx));
    div()
        .id("theme-field")
        .relative()
        .flex_none()
        .size(px(FIELD_SIDE))
        .rounded(radius::XL)
        .overflow_hidden()
        .bg(look.tone(FIELD_FILL))
        .debug_selector(|| "theme-field".into())
        .click_target()
        .on_mouse_down(MouseButton::Left, press)
        .on_mouse_up(MouseButton::Left, release)
        .on_mouse_up_out(MouseButton::Left, leave)
}

fn sheet(image: Option<Arc<RenderImage>>) -> impl IntoElement {
    let paint = move |bounds, (), window: &mut Window, _: &mut App| {
        paint_ground(window, bounds, image);
    };
    canvas(|_, _, _| (), paint).absolute().inset_0()
}

fn paint_ground(
    window: &mut Window,
    bounds: Bounds<Pixels>,
    image: Option<Arc<RenderImage>>,
) {
    if let Some(image) = image {
        blit(window, (bounds, bounds), radius::XL, image);
    }
}

fn hint() -> Div {
    div()
        .absolute()
        .inset_0()
        .flex()
        .items_center()
        .justify_center()
        .text_size(text_size::XS)
        .font_weight(FontWeight::SEMIBOLD)
        .debug_selector(|| "theme-hint".into())
        .child("Click to add a color")
}

fn dots(
    picker: &ThemePicker,
    look: &Look,
    cx: &mut Context<'_, ThemePicker>,
) -> Vec<Stateful<Div>> {
    let clock: (Instant, Motion) = (cx.background_executor().now(), Motion::of(cx));
    let colors = picker
        .edit
        .theme()
        .field()
        .dots()
        .iter()
        .map(|dot| dot.color());
    let mut placed = colors.zip(picker.field.travel.shown(clock));
    let first = placed.next();
    let primary = first.map(|shown| primary_grip(dot(look, shown, PRIMARY), cx));
    let free = picker.edit.theme().field().harmony() == Harmony::Free;
    let others = (1..).zip(placed).map(|(index, shown)| {
        let other = dot(look, shown, OTHER)
            .id(("theme-dot", index))
            .debug_selector(move || format!("theme-dot-{index}"));
        other.when(free, |other| grip(other, index, cx))
    });
    others.chain(primary).collect()
}

fn dot(
    look: &Look,
    shown: (Rgb, [f32; 2]),
    size: DotSize,
) -> Div {
    let ((color, [x, y]), [side, border]) = (shown, size);
    let ring = BoxShadow {
        color: look.tone(DOT_RING).into(),
        offset: point(px(0.0), px(0.0)),
        blur_radius: px(0.0),
        spread_radius: px(RING),
        inset: false,
    };
    div()
        .absolute()
        .left(px(x - side / 2.0))
        .top(px(y - side / 2.0))
        .size(px(side))
        .rounded_full()
        .border(px(border))
        .border_color(white())
        .bg(color_of(color))
        .when(look.appearance() == Appearance::Dark, |dot| {
            dot.shadow(vec![ring])
        })
}

fn grip(
    dot: Stateful<Div>,
    index: usize,
    cx: &mut Context<'_, ThemePicker>,
) -> Stateful<Div> {
    let grab = cx.listener(move |picker: &mut ThemePicker, _, _, _| picker.grab(index));
    dot.click_target()
        .occlude()
        .cursor_pointer()
        .on_mouse_down(MouseButton::Left, grab)
}

fn primary_grip(
    primary: Div,
    cx: &mut Context<'_, ThemePicker>,
) -> Stateful<Div> {
    let remove = cx.listener(|picker: &mut ThemePicker, _, _, cx| picker.remove_primary(cx));
    grip(primary.id("theme-primary"), 0, cx)
        .debug_selector(|| "theme-primary".into())
        .on_mouse_up(MouseButton::Right, remove)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::{dots, open};

    #[gpui::test]
    fn the_field_and_its_dots_have_zens_sizes(cx: &mut TestAppContext) {
        const CASES: &[(&str, f32)] = &[
            ("theme-card", 364.0),
            ("theme-field", 342.0),
            ("theme-primary", 38.0),
            ("theme-dot-1", 20.0),
            ("theme-dot-2", 20.0),
        ];
        let editor = open(cx, dots(3));
        for &(selector, side) in CASES {
            let bounds = editor.window.debug_bounds(selector).expect(selector);
            let width = f32::from(bounds.size.width);
            assert!((width - side).abs() < 0.5, "{selector}: {width}");
        }
    }
}
