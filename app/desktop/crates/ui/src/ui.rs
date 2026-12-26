use gpui::App;

use crate::display::ShimmerClock;
use crate::foundation::Appearance;
use crate::foundation::Error;
use crate::foundation::Motion;
use crate::foundation::Theme;
use crate::foundation::design::tokens::text::font;

pub fn init(cx: &mut App) -> Result<(), Error> {
    font::register(cx)?;
    cx.set_text_rendering_mode(gpui::TextRenderingMode::Grayscale);
    let system = Appearance::from(cx.window_appearance());
    Theme::default().with_system(system).install(cx);
    cx.set_global(Motion::default());
    crate::foundation::Modality::install(cx);
    cx.set_global(ShimmerClock::starting_now());
    bind_keys(cx);
    Ok(())
}

fn bind_keys(cx: &mut App) {
    cx.bind_keys(crate::display::floating::dialog_bindings());
    cx.bind_keys(crate::control::text_input_bindings());
    cx.bind_keys(crate::control::text_area_bindings());
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::foundation::assets;

    #[gpui::test]
    fn init_installs_the_globals_and_registers_fonts(cx: &mut TestAppContext) {
        cx.update(|cx| {
            assert!(init(cx).is_ok());
            assert_eq!(
                Theme::app(cx),
                Theme::default().with_system(Appearance::from(cx.window_appearance()))
            );
            assert!(cx.try_global::<Motion>().is_some());
        });
        let _ = assets();
    }

    #[gpui::test]
    fn init_draws_text_in_grayscale(cx: &mut TestAppContext) {
        cx.update(|cx| {
            assert!(init(cx).is_ok());
            assert_eq!(cx.text_rendering_mode(), gpui::TextRenderingMode::Grayscale);
        });
    }

    #[gpui::test]
    fn the_dialog_and_both_text_fields_get_their_keys(cx: &mut TestAppContext) {
        const CASES: [&str; 3] = [
            "ui_dialog::CloseDialog",
            "ui_text_input::Submit",
            "ui_text_area::Newline",
        ];
        cx.update(bind_keys);
        let keymap = cx.update(|cx| cx.key_bindings());
        for action in CASES {
            let keymap = keymap.borrow();
            let bound = keymap
                .bindings()
                .any(|binding| binding.action().name() == action);
            assert!(bound, "{action}");
        }
    }
}
