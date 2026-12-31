use std::sync::Arc;

use platform::{OnPress, OnWindow, PageAsks, PageFrame};

use crate::hosted_page::view::{Config, Kind, PageEvent, PageHandler};

pub(crate) fn hearing_asks(
    config: &Config,
    frame: &PageFrame,
) -> Option<PageAsks> {
    let handler = asker(config)?;
    let (pressed, asked) = (Arc::clone(handler), Arc::clone(handler));
    let on_press = OnPress::new(move || {
        pressed(PageEvent::Pressed);
    });
    let on_window = OnWindow::new(move |url| {
        asked(PageEvent::NewWindow(url));
    });
    PageAsks::of(frame, on_press, on_window)
}

fn asker(config: &Config) -> Option<&PageHandler> {
    let handler = config.on_page.as_ref();
    handler.filter(|_| config.kind == Kind::Browser)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::backend::native::ios::test_support::hidden_page;

    #[test]
    fn only_a_site_in_the_browser_asks_for_windows() {
        let heard: PageHandler = Arc::new(|_| true);
        let asks = |kind| {
            let page = hidden_page(Some(Arc::clone(&heard)));
            asker(&Config { kind, ..page }).is_some()
        };
        assert_eq!([asks(Kind::Core), asks(Kind::Browser)], [false, true]);
    }
}
