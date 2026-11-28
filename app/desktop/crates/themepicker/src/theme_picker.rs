mod editing;
mod picker_memory;

use std::sync::Arc;
use std::time::Instant;

use gpui::{
    App, Context, Div, EventEmitter, FocusHandle, Focusable, InteractiveElement as _, IntoElement,
    ParentElement as _, Render, RenderImage, Styled as _, Window, div, px,
};
use gradient::SpaceTheme;
use ui::{Motion, radius};

use crate::custom_colors::CustomColors;
use crate::dot_field::DotField;
use crate::look::{CARD_SPACE, CARD_WIDTH, Look};
use crate::opacity_wave::OpacityWave;
use crate::picker_event::PickerEvent;
use crate::picker_setup::PickerSetup;
use crate::swatches::Swatches;
use crate::texture_knob::TextureKnob;

pub use picker_memory::PickerMemory;

/// The theme editor of one space.
#[derive(Debug)]
pub struct ThemePicker {
    pub(crate) theme: SpaceTheme,
    pub(crate) setup: PickerSetup,
    pub(crate) field: DotField,
    pub(crate) swatches: Swatches,
    pub(crate) wave: OpacityWave,
    pub(crate) knob: TextureKnob,
    pub(crate) custom: CustomColors,
    focus: FocusHandle,
    unsaved: bool,
}

impl ThemePicker {
    /// The editor showing `theme`.
    pub fn new(
        theme: SpaceTheme,
        (setup, memory): (PickerSetup, PickerMemory),
        cx: &mut Context<'_, Self>,
    ) -> Self {
        cx.on_release(Self::release).detach();
        let mut picker = Self {
            field: DotField::resting(theme.field().dots()),
            swatches: Swatches::on_page(memory.page),
            wave: OpacityWave::new(cx.focus_handle().tab_stop(true), memory.ticked),
            knob: TextureKnob::resting(theme.texture()),
            custom: CustomColors::new(setup.entry, cx),
            focus: cx.focus_handle(),
            unsaved: false,
            theme,
            setup,
        };
        if memory.swallows_click {
            picker.knob.swallow_click();
        }
        picker.watch_fields(cx);
        picker
    }

    /// The theme as edited so far.
    pub fn theme(&self) -> &SpaceTheme {
        &self.theme
    }

    /// What the next editor of this window starts from.
    pub fn memory(&self) -> PickerMemory {
        PickerMemory {
            ticked: self.wave.ticked(),
            page: self.swatches.page(),
            swallows_click: self.knob.swallows_click(),
        }
    }

    fn images(&self) -> Vec<Arc<RenderImage>> {
        let drawn = self.field.drawn().into_iter();
        drawn
            .chain(self.swatches.drawn())
            .chain(self.knob.drawn())
            .collect()
    }

    fn release(
        &mut self,
        cx: &mut App,
    ) {
        self.images()
            .into_iter()
            .for_each(|image| cx.drop_image(image, None));
    }
}

pub(crate) fn clock(cx: &App) -> (Instant, Motion) {
    (cx.background_executor().now(), Motion::of(cx))
}

fn card(look: &Look) -> Div {
    let palette = look.palette();
    div()
        .flex()
        .flex_col()
        .min_h_0()
        .w(px(CARD_WIDTH))
        .p(px(CARD_SPACE))
        .gap(px(CARD_SPACE))
        .rounded(radius::XXL)
        .border_1()
        .border_color(palette.border())
        .bg(palette.popover())
        .text_color(palette.foreground())
        .font_family(look.family())
        .debug_selector(|| "theme-card".into())
}

impl ThemePicker {
    fn controls_row(
        &mut self,
        look: &Look,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Div {
        div()
            .flex()
            .items_center()
            .gap(px(CARD_SPACE))
            .pt(px(CARD_SPACE))
            .child(self.wave_view(look, (window, cx)))
            .child(self.knob_view(look, (window, cx)))
    }
}

impl EventEmitter<PickerEvent> for ThemePicker {}

impl Focusable for ThemePicker {
    fn focus_handle(
        &self,
        _: &App,
    ) -> FocusHandle {
        self.focus.clone()
    }
}

impl Render for ThemePicker {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let (look, now) = (Look::of(cx), clock(cx));
        let moving = [
            self.field.is_running(now),
            self.swatches.is_running(now),
            self.knob.is_running(now),
            self.custom.is_running(now),
        ];
        if moving.contains(&true) {
            window.request_animation_frame();
        }
        let field = self.field_view(&look, (window, cx));
        let swatches = self.swatch_row(&look, (window, cx));
        card(&look)
            .track_focus(&self.focus)
            .child(field)
            .child(swatches)
            .child(self.controls_row(&look, (window, cx)))
            .child(self.custom_block(&look, cx))
    }
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, Entity, MouseButton, TestAppContext, point, px};
    use gradient::{Backing, CustomColor};
    use ui::ThemeMode;

    use super::*;
    use crate::custom_colors::ColorEntry;
    use crate::test_support::{dots, open, reopen};

    const RED: [u8; 3] = [253, 99, 101];

    struct Host(Option<Entity<ThemePicker>>);

    impl Render for Host {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div().children(self.0.clone())
        }
    }

    #[gpui::test]
    fn the_next_editor_keeps_the_page_and_the_swallowed_click(cx: &mut TestAppContext) {
        let mut first = open(cx, SpaceTheme::default());
        first.click("theme-page-right");
        let handle = first.center("theme-knob-handle");
        let outside = handle - point(px(120.0), px(0.0));
        first.press(handle, MouseButton::Left);
        first.drag_to(outside);
        first.release(outside, MouseButton::Left);
        let memory = first
            .picker
            .read_with(first.window, |picker, _| picker.memory());
        let mut next = reopen(cx, memory);
        assert_eq!(
            next.picker.read_with(next.window, |p, _| p.memory()),
            memory
        );
        assert_eq!(memory.page, 1, "the page turned to");
        next.click("theme-knob");
        assert_eq!(next.theme(), SpaceTheme::default(), "swallowed");
    }

    #[gpui::test]
    fn the_slider_ticks_once_per_new_tenth(cx: &mut TestAppContext) {
        let editor = open(cx, dots(1));
        let heard = [0.30, 0.34, 0.36, 0.44, 0.46, 0.36].map(|value| {
            editor
                .picker
                .update(editor.window, |picker, cx| picker.slide(value, cx));
            editor.ticks()
        });
        assert_eq!(heard, [1, 0, 1, 0, 1, 1], "one per new tenth");
        assert!((editor.theme().opacity() - 0.36).abs() < 1e-9, "kept");
    }

    #[gpui::test]
    fn a_click_on_an_empty_field_places_the_primary(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        assert!(editor.window.debug_bounds("theme-hint").is_some(), "hint");
        let at = editor.in_field(300.0, 171.0);
        editor.click_at(at);
        assert_eq!(editor.colors(), [RED], "one dot");
        let changed = PickerEvent::Changed(editor.theme());
        assert_eq!(editor.events(), [changed], "told once");
        assert!(editor.window.debug_bounds("theme-hint").is_none(), "gone");
        assert_eq!(editor.center("theme-primary"), at, "drawn there");
    }

    #[gpui::test]
    fn dragging_the_primary_stops_at_the_circle(cx: &mut TestAppContext) {
        let mut editor = open(cx, dots(1));
        let (from, past) = (
            editor.center("theme-primary"),
            editor.in_field(600.0, 171.0),
        );
        editor.press(from, MouseButton::Left);
        editor.drag_to(past);
        assert_eq!(editor.primary(), Some((342.0, 171.0)), "on the rim");
        let rim = editor.in_field(342.0, 171.0);
        assert_eq!(editor.center("theme-primary"), rim, "follows at once");
        editor.release(past, MouseButton::Left);
        let moved = editor.theme();
        let shown = PickerEvent::Previewed(moved.clone());
        let kept = PickerEvent::Changed(moved);
        assert_eq!(editor.events(), [shown, kept], "one move");
    }

    #[gpui::test]
    fn the_other_dots_follow_a_drag_at_once_and_a_click_on_a_spring(cx: &mut TestAppContext) {
        let mut editor = open(cx, dots(2));
        let (from, below) = (
            editor.center("theme-primary"),
            editor.in_field(171.0, 300.0),
        );
        editor.press(from, MouseButton::Left);
        editor.drag_to(below);
        let opposite = editor.in_field(171.0, 42.0);
        assert_eq!(editor.center("theme-dot-1"), opposite, "dragged");
        editor.release(below, MouseButton::Left);
        let left = editor.in_field(42.0, 171.0);
        editor.window.simulate_click(left, gpui::Modifiers::none());
        assert_eq!(editor.center("theme-dot-1"), opposite, "not there yet");
        editor.settle();
        let right = editor.in_field(300.0, 171.0);
        assert_eq!(editor.center("theme-dot-1"), right, "arrived");
    }

    #[gpui::test]
    fn a_drag_release_is_not_also_a_click(cx: &mut TestAppContext) {
        let mut editor = open(cx, dots(1));
        let beside = editor.in_field(310.0, 171.0);
        editor.press(beside, MouseButton::Left);
        editor.release(beside, MouseButton::Left);
        assert_eq!(editor.events(), [], "a press on the primary is a drag");
        let empty = editor.in_field(100.0, 171.0);
        editor.press(empty, MouseButton::Left);
        editor.release(empty, MouseButton::Left);
        assert_eq!(editor.events().len(), 1, "the next click places");
    }

    #[gpui::test]
    fn only_the_primary_can_be_dragged(cx: &mut TestAppContext) {
        let mut editor = open(cx, dots(2));
        let (other, down) = (editor.center("theme-dot-1"), editor.in_field(171.0, 250.0));
        editor.press(other, MouseButton::Left);
        editor.drag_to(down);
        assert_eq!(editor.events(), [], "no drag");
        editor.release(down, MouseButton::Left);
        assert_eq!(editor.primary(), Some((171.0, 250.0)), "a click");
    }

    #[gpui::test]
    fn right_clicking_the_primary_removes_it(cx: &mut TestAppContext) {
        let mut editor = open(cx, dots(2));
        let other = editor.center("theme-dot-1");
        editor.press(other, MouseButton::Right);
        editor.release(other, MouseButton::Right);
        assert_eq!(editor.events(), [], "only the primary listens");
        let primary = editor.center("theme-primary");
        editor.press(primary, MouseButton::Right);
        editor.release(primary, MouseButton::Right);
        assert_eq!(editor.primary(), Some((42.0, 171.0)), "the second leads");
        assert_eq!(editor.colors().len(), 1, "one left");
        assert_eq!(editor.center("theme-primary"), other, "where it was");
    }

    #[gpui::test]
    fn the_scheme_buttons_ask_for_a_mode(cx: &mut TestAppContext) {
        const CASES: &[(&str, ThemeMode)] = &[
            ("theme-scheme-dark", ThemeMode::Dark),
            ("theme-scheme-light", ThemeMode::Light),
            ("theme-scheme-auto", ThemeMode::System),
        ];
        let mut editor = open(cx, SpaceTheme::default());
        for &(selector, mode) in CASES {
            editor.click(selector);
            assert_eq!(editor.events(), [PickerEvent::Scheme(mode)], "{selector}");
        }
        assert!(editor.colors().is_empty(), "the field did not hear them");
    }

    #[gpui::test]
    fn add_remove_and_harmony_follow_the_colour_count(cx: &mut TestAppContext) {
        const BUTTONS: [&str; 3] = ["theme-add", "theme-remove", "theme-harmony"];
        let mut editor = open(cx, SpaceTheme::default());
        for button in BUTTONS {
            editor.click(button);
        }
        assert_eq!(editor.events(), [], "nothing without colours");
        let right = editor.in_field(300.0, 171.0);
        editor.click_at(right);
        editor.click("theme-add");
        editor.click("theme-add");
        assert_eq!(editor.colors().len(), 3, "added");
        editor.events();
        editor.click("theme-add");
        assert_eq!(editor.events(), [], "full");
        editor.click("theme-harmony");
        assert_eq!(editor.events().len(), 1, "cycled");
        editor.click("theme-remove");
        editor.click("theme-remove");
        editor.events();
        editor.click("theme-harmony");
        assert_eq!(editor.events(), [], "one colour has no harmony");
    }

    #[gpui::test]
    fn custom_colours_count_towards_the_buttons(cx: &mut TestAppContext) {
        let mut theme = dots(1);
        let custom = CustomColor::parse("#112233", 1.0).expect("a colour");
        theme.add_custom(custom.clone());
        theme.add_custom(custom);
        let mut editor = open(cx, theme);
        editor.click("theme-add");
        assert_eq!(editor.events(), [], "three colours are full");
    }

    #[gpui::test]
    fn the_second_page_s_first_swatch_gives_three_dots(cx: &mut TestAppContext) {
        const THREE: [[u8; 3]; 3] = [[242, 234, 228], [237, 242, 221], [242, 222, 230]];
        let mut editor = open(cx, SpaceTheme::default());
        editor.click("theme-page-right");
        editor.click("theme-swatch-1-0");
        assert_eq!(editor.colors(), THREE, "the preset");
        assert_eq!(editor.events().len(), 1, "the page turn said nothing");
    }

    #[gpui::test]
    fn the_page_carets_stop_at_both_ends(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        let first = editor.center("theme-swatch-0-0");
        editor.click("theme-page-left");
        assert_eq!(editor.center("theme-swatch-0-0"), first, "at the start");
        (0..9).for_each(|_| editor.click("theme-page-right"));
        assert_eq!(editor.center("theme-swatch-6-0"), first, "the last page");
        editor.click("theme-page-left");
        assert_eq!(editor.center("theme-swatch-5-0"), first, "no overshoot");
    }

    #[gpui::test]
    fn closing_the_editor_drops_its_images(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("fonts"));
        let setup = PickerSetup::new(Backing::Opaque, ColorEntry::Chooser);
        let picker = cx.new(|cx| {
            ThemePicker::new(SpaceTheme::default(), (setup, PickerMemory::default()), cx)
        });
        let shown = Host(Some(picker.clone()));
        let (host, window) = cx.add_window_view(|_, _| shown);
        window.run_until_parked();
        let images = picker.read_with(window, |picker, _| picker.images());
        assert!(!images.is_empty(), "drawn");
        drop(picker);
        host.update(window, |host, cx| {
            host.0 = None;
            cx.notify();
        });
        window.run_until_parked();
        window.update(|window, _| {
            window.refresh();
        });
        window.run_until_parked();
        window.update(|window, _| {
            let kept = images
                .iter()
                .filter(|image| window.has_image_atlas_entry(image));
            assert_eq!(kept.count(), 0, "dropped");
        });
    }
}
