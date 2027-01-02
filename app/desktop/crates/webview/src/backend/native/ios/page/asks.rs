use std::sync::Arc;

use platform::{OnLoad, OnPress, OnWindow, PageAsks, PageFrame, PageLoad};

use crate::hosted_page::view::{Config, Kind, PageEvent, PageHandler};

pub(crate) fn hearing_asks(
    config: &Config,
    frame: &PageFrame,
) -> Option<PageAsks> {
    let handler = asker(config)?;
    let [pressed, asked, loads] = std::array::from_fn(|_| Arc::clone(handler));
    let on_press = OnPress::new(move || {
        pressed(PageEvent::Pressed);
    });
    let on_window = OnWindow::new(move |url| {
        asked(PageEvent::NewWindow(url));
    });
    let on_load = OnLoad::new(move |load| {
        loads(event_of(load));
    });
    PageAsks::of(frame, on_press, on_window, on_load)
}

fn event_of(load: PageLoad) -> PageEvent {
    match load {
        PageLoad::Begun(url) => PageEvent::Loading(url),
        PageLoad::Over(url) => PageEvent::Loaded(url),
        PageLoad::Failed(reason) => PageEvent::Unreached(reason),
    }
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
