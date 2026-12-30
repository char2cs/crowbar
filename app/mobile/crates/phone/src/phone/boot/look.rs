use gpui::{App, Subscription, Window};
use ui::{Appearance, Theme};

pub fn dress(cx: &mut App) -> Result<(), ui::Error> {
    ui::init(cx)
}

pub fn follow_the_system(window: &Window) -> Subscription {
    window.observe_window_appearance(|window, cx| {
        let system = Appearance::from(window.appearance());
        Theme::app(cx).with_system(system).install(cx);
        window.refresh();
    })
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
}
