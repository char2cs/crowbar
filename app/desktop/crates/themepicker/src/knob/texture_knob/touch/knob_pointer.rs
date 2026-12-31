use gpui::{Context, MouseMoveEvent, Pixels, Point, ScrollEvent, Window};
use gradient::Turn;

use crate::knob::texture_knob::knob_handle::grab_box;
use crate::knob::texture_knob::touch::knob_gesture::KnobGesture;
use crate::palette::look::narrow;
use crate::picker_event::PickerEvent;
use crate::theme_picker::ThemePicker;

impl ThemePicker {
    pub(in super::super) fn press_knob(&mut self) {
        self.knob.gesture = KnobGesture::Pressed;
    }

    pub(in super::super) fn grab_handle(&mut self) {
        self.knob.gesture = KnobGesture::Turning;
        self.knob.swallows_click = false;
    }

    pub(in super::super) fn turn_handle(
        &mut self,
        event: &MouseMoveEvent,
        cx: &mut Context<'_, Self>,
    ) {
        if self.knob.gesture != KnobGesture::Turning {
            return;
        }
        self.knob.swallows_click = true;
        let from_centre = event.position - self.knob.bounds.center();
        let mut texture = self.edit.theme().texture();
        texture.turn_to(f64::from(from_centre.x), f64::from(from_centre.y));
        if texture == self.edit.theme().texture() {
            return;
        }
        cx.emit(PickerEvent::Tick);
        self.change(|theme| *theme.texture_mut() = texture, cx);
    }

    pub(in super::super) fn release_knob(
        &mut self,
        at: Point<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        let inside = self.knob.bounds.contains(&at);
        let handle = grab_box(
            self.knob.bounds,
            narrow(self.edit.theme().texture().value()),
        );
        match std::mem::take(&mut self.knob.gesture) {
            KnobGesture::Pressed if inside => self.click_knob(cx),
            KnobGesture::Turning if inside || handle.contains(&at) => {
                self.knob.swallows_click = false;
            },
            _ => {},
        }
        self.commit(cx);
    }

    pub(in super::super) fn swipe_knob(
        &mut self,
        event: &ScrollEvent,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let moved = event.delta.pixel_delta(window.line_height()).x;
        let now = cx.background_executor().now();
        if let Some(turn) = self.knob.swipe.turn(-f64::from(moved), now) {
            self.cycle_texture(turn, cx);
        }
    }

    fn click_knob(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if std::mem::take(&mut self.knob.swallows_click) {
            return;
        }
        self.cycle_texture(Turn::Next, cx);
    }

    fn cycle_texture(
        &mut self,
        turn: Turn,
        cx: &mut Context<'_, Self>,
    ) {
        cx.emit(PickerEvent::Tick);
        self.change(|theme| theme.texture_mut().cycle(turn), cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{
        Modifiers, MouseButton, Pixels, Point, ScrollDelta, ScrollEvent, ScrollSource,
        TestAppContext, TouchPhase, point, px,
    };
    use gradient::{SpaceTheme, TextureKind};

    use crate::test_support::{Opened, open};

    fn kind(editor: &Opened<'_>) -> TextureKind {
        editor.theme().texture().kind()
    }

    fn scroll(
        editor: &mut Opened<'_>,
        position: Point<Pixels>,
        moved: f32,
    ) {
        let delta = ScrollDelta::Pixels(point(px(moved), px(0.0)));
        editor.window.simulate_event(ScrollEvent {
            position,
            delta,
            modifiers: Modifiers::none(),
            touch_phase: TouchPhase::Moved,
            source: ScrollSource::Pointer,
        });
    }

    #[gpui::test]
    fn a_swipe_over_the_knob_steps_both_ways(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        let position = editor.center("theme-knob");
        let cases = [(-50.0, TextureKind::Sand), (50.0, TextureKind::Grain)];
        for (moved, reached) in cases {
            scroll(&mut editor, position, moved);
            assert_eq!(kind(&editor), reached, "{moved}");
            assert_eq!(editor.ticks(), 1, "{moved}");
            editor.settle();
        }
    }

    #[gpui::test]
    fn a_drag_let_go_outside_swallows_the_next_click(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        let handle = editor.center("theme-knob-handle");
        let outside = handle - point(px(120.0), px(0.0));
        editor.press(handle, MouseButton::Left);
        editor.drag_to(outside);
        editor.release(outside, MouseButton::Left);
        let turned = kind(&editor);
        editor.click("theme-knob");
        assert_eq!(kind(&editor), turned, "swallowed");
        editor.click("theme-knob");
        assert_ne!(kind(&editor), turned, "the one after cycles");
    }

    #[gpui::test]
    fn a_click_on_the_handle_does_nothing(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        editor.click("theme-knob-handle");
        assert_eq!(editor.events(), [], "ignored");
    }
}
