use gpui::{App, WindowId};
use panehost::WindowLook;
use ui::Theme;

use crate::workspace::part::trouble::Trouble as _;

pub(crate) fn look_of(
    window: WindowId,
    cx: &App,
) -> WindowLook {
    let theme = Theme::in_window(window, cx).settled();
    WindowLook {
        theme: ideshell::tokens_of(theme).or_tell("telling the pages the colors"),
        background: Some(ideshell::surface_color(theme)),
        ..WindowLook::default()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    struct Blank;

    impl gpui::Render for Blank {
        fn render(
            &mut self,
            _: &mut gpui::Window,
            _: &mut gpui::Context<'_, Self>,
        ) -> impl gpui::IntoElement {
            gpui::Empty
        }
    }

    #[gpui::test]
    fn a_page_is_told_the_colors_and_what_is_behind_it(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let (_, cx) = cx.add_window_view(|_, _| Blank);
        let look = cx.update(|window, cx| look_of(window.window_handle().window_id(), cx));
        assert!(look.theme.is_some());
        assert!(look.background.is_some());
    }
}
