use gpui::prelude::FluentBuilder as _;
use gpui::{
    Context, Div, InteractiveElement as _, MouseButton, MouseUpEvent, ParentElement as _, Stateful,
    Styled as _, Window, div, px,
};
use ui::{ClickTarget as _, Motion, Tooltip};

use crate::knob::knob_button::drag_probe;
use crate::knob::texture_knob::dial::knob_dial::{disc, face, ticks};
use crate::knob::texture_knob::knob_handle::handle;
use crate::knob::texture_knob::knob_side;
use crate::palette::look::{Look, narrow};
use crate::theme_picker::ThemePicker;

const TIP: &str = "Click or swipe to change the texture style";
const FAINTEST: f64 = 0.5;

impl ThemePicker {
    pub(crate) fn knob_view(
        &mut self,
        look: &Look,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Div {
        let side = knob_side(self.edit.backing());
        let texture = self.edit.theme().texture();
        let image = self.knob.faces.face(texture.kind(), window.scale_factor());
        let opacity = narrow(texture.kind().alpha() * texture.value().max(FAINTEST));
        let clock = (cx.background_executor().now(), Motion::of(cx));
        let knob = surface(side, cx)
            .children(ticks(look, side, self.knob.ring.shown(clock)))
            .when_some(image, |knob, image| knob.child(face(image, side, opacity)))
            .child(disc(look, side))
            .child(handle(look, (side, narrow(texture.value())), cx));
        div()
            .flex_none()
            .child(Tooltip::new("theme-knob-tip", TIP, knob))
    }
}

fn surface(
    side: f32,
    cx: &mut Context<'_, ThemePicker>,
) -> Stateful<Div> {
    let probe = drag_probe(
        cx.entity().downgrade(),
        |picker: &mut ThemePicker, bounds| picker.knob.bounds = bounds,
        ThemePicker::turn_handle,
    );
    let press = cx.listener(|picker: &mut ThemePicker, _, _, _| picker.press_knob());
    let release = cx.listener(|picker: &mut ThemePicker, event: &MouseUpEvent, _, cx| {
        picker.release_knob(event.position, cx);
    });
    let outside = cx.listener(|picker: &mut ThemePicker, event: &MouseUpEvent, _, cx| {
        picker.release_knob(event.position, cx);
    });
    let swipe = cx.listener(|picker: &mut ThemePicker, event, window, cx| {
        picker.swipe_knob(event, window, cx);
    });
    div()
        .id("theme-knob")
        .relative()
        .size(px(side))
        .debug_selector(|| "theme-knob".into())
        .click_target()
        .on_mouse_down(MouseButton::Left, press)
        .on_mouse_up(MouseButton::Left, release)
        .on_mouse_up_out(MouseButton::Left, outside)
        .on_scroll(swipe)
        .child(probe)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::{dots, open};

    #[gpui::test]
    fn the_knob_sits_beside_the_wave(cx: &mut TestAppContext) {
        let editor = open(cx, dots(1));
        let wave = editor.window.debug_bounds("theme-wave").expect("a wave");
        let knob = editor.window.debug_bounds("theme-knob").expect("a knob");
        assert!((f32::from(knob.size.width) - 65.0).abs() < 0.5, "{knob:?}");
        let gap = f32::from(knob.left() - wave.right());
        assert!((gap - 20.0).abs() < 0.5, "padding and gap: {gap}");
        assert!((f32::from(wave.size.width) - 247.0).abs() < 0.5, "{wave:?}");
    }
}
