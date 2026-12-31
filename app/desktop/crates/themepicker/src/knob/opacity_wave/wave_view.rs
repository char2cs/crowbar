use gpui::prelude::FluentBuilder as _;
use gpui::{
    BoxShadow, Context, Div, FocusHandle, InteractiveElement as _, KeyDownEvent, MouseButton,
    MouseDownEvent, ParentElement as _, Stateful, Styled as _, Window, div, px, relative,
};
use ui::{ClickTarget as _, Modality, focus_ring};

use crate::knob::knob_button::drag_probe;
use crate::knob::opacity_wave::wave_stroke::wave_stroke;
use crate::knob::opacity_wave::{INPUT_PADDING, progress, thumb_size};
use crate::palette::look::{Look, THUMB_FILL, TRACK_FILL, WAVE_FAINT, WAVE_STRONG};
use crate::theme_picker::ThemePicker;

const HEIGHT: f32 = 55.0;
const SIDE_PADDING: f32 = 10.0;
const BOTTOM_MARGIN: f32 = 10.0;
const TRACK_LEFT: f32 = 3.0;
const TRACK_RIGHT: f32 = 5.0;
const TRACK_HEIGHT: f32 = 16.0;

impl ThemePicker {
    pub(crate) fn wave_view(
        &mut self,
        look: &Look,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Div {
        let rings = Modality::rings(&self.wave.focus, window, cx);
        let ring = rings.then(|| focus_ring(look.palette()));
        let slid = (self.edit.theme().color_count() > 0)
            .then(|| progress(self.edit.strength(), self.edit.backing()));
        let inks = [look.tone(WAVE_STRONG), look.tone(WAVE_FAINT)];
        let stage = div()
            .relative()
            .w_full()
            .h(px(HEIGHT))
            .debug_selector(|| "theme-wave".into())
            .child(track(look))
            .child(wave_stroke(inks, slid))
            .when_some(slid, |stage, shown| {
                let thumb = thumb(look, shown, ring.unwrap_or_default());
                stage.child(slider(&self.wave.focus, cx).child(thumb))
            });
        div()
            .flex_1()
            .min_w_0()
            .px(px(SIDE_PADDING))
            .mb(px(BOTTOM_MARGIN))
            .child(stage)
    }
}

fn track(look: &Look) -> Div {
    div()
        .absolute()
        .left(px(TRACK_LEFT))
        .right(px(TRACK_RIGHT))
        .top(px((HEIGHT - TRACK_HEIGHT) / 2.0))
        .h(px(TRACK_HEIGHT))
        .rounded_full()
        .bg(look.tone(TRACK_FILL))
}

fn slider(
    focus: &FocusHandle,
    cx: &mut Context<'_, ThemePicker>,
) -> Stateful<Div> {
    let probe = drag_probe(
        cx.entity().downgrade(),
        |picker: &mut ThemePicker, bounds| picker.wave.bounds = bounds,
        ThemePicker::drag_slider,
    );
    let press = cx.listener(|picker: &mut ThemePicker, event: &MouseDownEvent, _, cx| {
        picker.press_slider(event.position, cx);
    });
    let release = cx.listener(|picker: &mut ThemePicker, _, _, cx| picker.let_go_slider(cx));
    let leave = cx.listener(|picker: &mut ThemePicker, _, _, cx| picker.let_go_slider(cx));
    let key = cx.listener(|picker: &mut ThemePicker, event: &KeyDownEvent, _, cx| {
        picker.key_slider(&event.keystroke, cx);
    });
    div()
        .id("theme-slider")
        .absolute()
        .inset_0()
        .debug_selector(|| "theme-slider".into())
        .track_focus(focus)
        .on_key_down(key)
        .click_target()
        .on_mouse_down(MouseButton::Left, press)
        .on_mouse_up(MouseButton::Left, release)
        .on_mouse_up_out(MouseButton::Left, leave)
        .child(probe)
}

fn thumb(
    look: &Look,
    shown: f32,
    ring: Vec<BoxShadow>,
) -> Div {
    let [width, height] = thumb_size(shown);
    let pill = div()
        .absolute()
        .left(relative(shown))
        .w(px(width))
        .h(px(height))
        .rounded_full()
        .cursor_pointer()
        .bg(look.tone(THUMB_FILL))
        .shadow(ring)
        .debug_selector(|| "theme-thumb".into());
    div()
        .absolute()
        .left(px(INPUT_PADDING))
        .right(px(INPUT_PADDING + width))
        .top(px((HEIGHT - height) / 2.0))
        .h(px(height))
        .child(pill)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::{dots, open};

    type Case = (f64, [f32; 2], f32);

    #[gpui::test]
    fn the_thumb_grows_and_travels_with_the_strength(cx: &mut TestAppContext) {
        const CASES: &[Case] = &[(0.25, [10.0, 40.0], 0.0), (0.8, [25.0, 55.0], 1.0)];
        let mut editor = open(cx, dots(1));
        for &(value, [width, height], share) in CASES {
            editor
                .picker
                .update(editor.window, |picker, cx| picker.slide(value, cx));
            editor.settle();
            let slider = editor.window.debug_bounds("theme-slider").expect("slider");
            let thumb = editor.window.debug_bounds("theme-thumb").expect("thumb");
            let left = 5.0 + share * (f32::from(slider.size.width) - 10.0 - width);
            let found = f32::from(thumb.left() - slider.left());
            assert!((found - left).abs() < 0.5, "{value}: {found} {left}");
            assert!((f32::from(thumb.size.width) - width).abs() < 0.5, "{value}");
            assert!(
                (f32::from(thumb.size.height) - height).abs() < 0.5,
                "{value}"
            );
        }
    }
}
