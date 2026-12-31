use gpui::App;

pub fn dress(cx: &mut App) -> Result<(), ui::Error> {
    ui::init(cx)?;
    editorview::init(cx);
    Ok(())
}

#[cfg(test)]
mod tests {
    use gpui::{Empty, TestAppContext};
    use ui::{Appearance, Surface, Theme};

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
}
