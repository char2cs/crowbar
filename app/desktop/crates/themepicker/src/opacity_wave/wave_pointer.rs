use gpui::{Context, MouseMoveEvent, Pixels, Point};

use crate::opacity_wave::{STEP, progress, value_at};
use crate::picker_event::PickerEvent;
use crate::theme_picker::ThemePicker;

impl ThemePicker {
    pub(super) fn strength(&self) -> f64 {
        let floor = self.setup.backing.opacity_floor();
        let ceiling = self.setup.backing.opacity_ceiling();
        self.theme.opacity().clamp(floor, ceiling)
    }

    pub(crate) fn slide(
        &mut self,
        value: f64,
        cx: &mut Context<'_, Self>,
    ) {
        if (value - self.strength()).abs() < STEP / 2.0 {
            return;
        }
        if self.wave.ticks(value) {
            cx.emit(PickerEvent::Tick);
        }
        self.edit(|theme| theme.set_opacity(value), cx);
    }

    pub(super) fn press_slider(
        &mut self,
        at: Point<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        self.wave.sliding = true;
        self.slide_to(at, cx);
    }

    pub(super) fn drag_slider(
        &mut self,
        event: &MouseMoveEvent,
        cx: &mut Context<'_, Self>,
    ) {
        if self.wave.sliding {
            self.slide_to(event.position, cx);
        }
    }

    pub(super) fn let_go_slider(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.wave.sliding = false;
        self.commit(cx);
    }

    fn slide_to(
        &mut self,
        at: Point<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        let bounds = self.wave.bounds;
        let backing = self.setup.backing;
        let x = f32::from(at.x - bounds.left());
        let shown = (
            f32::from(bounds.size.width),
            progress(self.strength(), backing),
        );
        self.slide(value_at(x, shown, backing), cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{MouseButton, Pixels, Point, TestAppContext, point, px};
    use gradient::SpaceTheme;

    use crate::test_support::{Opened, dots, open};

    fn along(
        editor: &mut Opened<'_>,
        share: f32,
    ) -> Point<Pixels> {
        let slider = editor
            .window
            .debug_bounds("theme-slider")
            .expect("a slider");
        point(slider.left() + slider.size.width * share, slider.center().y)
    }

    fn strength(editor: &Opened<'_>) -> f64 {
        editor.theme().opacity()
    }

    #[gpui::test]
    fn a_press_jumps_and_a_drag_follows_until_released(cx: &mut TestAppContext) {
        let mut editor = open(cx, dots(1));
        let (left, right) = (along(&mut editor, 0.0), along(&mut editor, 0.999));
        editor.press(right, MouseButton::Left);
        assert!((strength(&editor) - 0.8).abs() < 1e-9, "the ceiling");
        editor.drag_to(left - point(px(40.0), px(90.0)));
        assert!((strength(&editor) - 0.25).abs() < 1e-9, "the floor");
        editor.release(left, MouseButton::Left);
        editor.drag_to(right);
        assert!((strength(&editor) - 0.25).abs() < 1e-9, "let go");
    }

    #[gpui::test]
    fn a_press_on_the_value_shown_is_no_input(cx: &mut TestAppContext) {
        let mut editor = open(cx, dots(1));
        let thumb = editor.center("theme-thumb");
        editor.press(thumb, MouseButton::Left);
        assert_eq!(editor.events(), [], "unchanged");
    }

    #[gpui::test]
    fn an_empty_theme_has_a_wave_and_no_slider(cx: &mut TestAppContext) {
        let editor = open(cx, SpaceTheme::default());
        assert!(editor.window.debug_bounds("theme-wave").is_some(), "wave");
        assert!(
            editor.window.debug_bounds("theme-slider").is_none(),
            "slider"
        );
    }
}
