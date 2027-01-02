use gpui::{App, Rgba, Window};
use ui::{Appearance, Theme, Vibrancy};

pub fn dress(cx: &mut App) -> Result<(), ui::Error> {
    ui::init(cx)?;
    Theme::app(cx).with_vibrancy(Vibrancy::Veiled).install(cx);
    editorview::init(cx);
    Ok(())
}

pub fn stand_in(
    window: &Window,
    cx: &mut App,
) {
    let system = Appearance::from(window.appearance());
    Theme::app(cx).with_system(system).install(cx);
}

#[must_use]
pub fn ground(cx: &App) -> (f32, f32, f32) {
    let Rgba { r, g, b, .. } = Theme::app(cx).ground_color().into();
    (r, g, b)
}

#[cfg(test)]
mod tests {
    use gpui::{Empty, TestAppContext};
    use ui::Surface;

    use super::*;

    #[gpui::test]
    fn the_app_starts_in_the_desktop_s_colors(cx: &mut TestAppContext) {
        cx.update(|cx| assert!(dress(cx).is_ok()));
        let (_, cx) = cx.add_window_view(|_, _| Empty);
        cx.update(|window, cx| {
            let worn = Theme::of(window, cx).palette(Surface::Window).background();
            let system = Appearance::from(cx.window_appearance());
            let desktop = Theme::default().with_system(system);
            assert_eq!(worn, desktop.palette(Surface::Window).background());
        });
    }

    #[gpui::test]
    fn what_lies_under_the_first_frame_follows_the_window_it_opens_in(cx: &mut TestAppContext) {
        cx.update(|cx| assert!(dress(cx).is_ok()));
        let light = cx.update(|cx| ground(cx));
        cx.update(|cx| Theme::app(cx).with_system(Appearance::Dark).install(cx));
        let dark = cx.update(|cx| ground(cx));
        assert!(dark.1 < 0.2 && light.1 > 0.9, "{dark:?} {light:?}");
        let (_, cx) = cx.add_window_view(|_, _| Empty);
        cx.update(|window, cx| stand_in(window, cx));
        assert_eq!(cx.update(|_, cx| ground(cx)), light);
    }
}
