use gpui::{Context, Entity, Keystroke};
use gradient::Rgb;
use ui::{Pose, TextInput, TextInputEvent};

use crate::controls::unchorded;
use crate::custom_colors::opacity_text::stepped;
use crate::picker_event::PickerEvent;
use crate::theme_picker::{ThemePicker, clock};

const UP: f64 = 1.0;
const DOWN: f64 = -1.0;

impl ThemePicker {
    /// Shows `color` in the value control: the chooser's answer to
    /// [`PickerEvent::ChooseColor`].
    pub fn set_chosen(
        &mut self,
        color: Rgb,
        cx: &mut Context<'_, Self>,
    ) {
        self.custom.value.choose(color);
        cx.notify();
    }

    pub(crate) fn watch_fields(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let typed = self.custom.value.field().into_iter();
        typed
            .chain([&self.custom.opacity])
            .for_each(|field| cx.subscribe(field, dismiss_on_escape).detach());
    }

    pub(super) fn add_custom(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(color) = self.custom.entered(cx) else {
            return;
        };
        self.custom.reset(cx);
        self.edit(|theme| theme.add_custom(color), cx);
    }

    pub(super) fn remove_custom(
        &mut self,
        row: usize,
        cx: &mut Context<'_, Self>,
    ) {
        self.edit(|theme| theme.remove_custom(row), cx);
        self.custom.reveal.keep(self.theme.custom().len());
    }

    pub(super) fn hover_custom(
        &mut self,
        row: usize,
        pose: Pose,
        cx: &mut Context<'_, Self>,
    ) {
        self.custom.reveal.turn(row, pose, clock(cx));
        cx.notify();
    }

    pub(super) fn step_opacity(
        &mut self,
        stroke: &Keystroke,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(steps) = unchorded(stroke).and_then(steps_of) else {
            return;
        };
        cx.stop_propagation();
        let next = stepped(self.custom.opacity.read(cx).text(), steps);
        self.custom
            .opacity
            .update(cx, |input, cx| input.set_text(&next, cx));
    }
}

fn dismiss_on_escape(
    _: &mut ThemePicker,
    _: Entity<TextInput>,
    event: &TextInputEvent,
    cx: &mut Context<'_, ThemePicker>,
) {
    if matches!(event, TextInputEvent::Cancelled) {
        cx.emit(PickerEvent::Dismissed);
    }
}

fn steps_of(key: &str) -> Option<f64> {
    match key {
        "up" => Some(UP),
        "down" => Some(DOWN),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_up_and_down_step() {
        const CASES: &[(&str, Option<f64>)] =
            &[("up", Some(UP)), ("down", Some(DOWN)), ("left", None)];
        for &(key, steps) in CASES {
            assert_eq!(steps_of(key), steps, "{key}");
        }
    }
}
