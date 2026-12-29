use std::sync::Arc;

use gtk::gdk::keys::{Key, constants as keys};
use gtk::glib::Propagation;
use gtk::prelude::WidgetExt as _;
use webkit2gtk::WebViewExt as _;
use wry::{WebView, WebViewExtUnix as _};

use crate::hosted_page::view::{PageEvent, PageHandler};

pub(in super::super) fn report_page(
    view: &WebView,
    on_page: Option<&PageHandler>,
) {
    let Some(on_page) = on_page else {
        return;
    };
    report_pointer(view, Arc::clone(on_page));
    let printing = Arc::clone(on_page);
    view.webview()
        .connect_print(move |_, _| !may_show_a_dialog(Some(&printing)));
    follow_address(view, Arc::clone(on_page));
}

pub(in super::super) fn may_show_a_dialog(on_page: Option<&PageHandler>) -> bool {
    on_page.is_none_or(|on_page| on_page(PageEvent::DialogAsked))
}

fn report_pointer(
    view: &WebView,
    on_page: PageHandler,
) {
    let pressed = Arc::clone(&on_page);
    let keyed = Arc::clone(&on_page);
    view.webview().connect_key_press_event(move |_, event| {
        report_key(&keyed, event.keyval());
        Propagation::Proceed
    });
    view.webview().connect_button_press_event(move |_, _| {
        pressed(PageEvent::Pressed);
        Propagation::Proceed
    });
    view.webview().connect_motion_notify_event(move |_, event| {
        let (x, y) = event.position();
        on_page(PageEvent::PointerMoved { x, y });
        Propagation::Proceed
    });
}

fn report_key(
    on_page: &PageHandler,
    key: Key,
) {
    if activates(key) {
        on_page(PageEvent::Pressed);
    }
}

fn activates(key: Key) -> bool {
    [keys::Return, keys::KP_Enter, keys::space].contains(&key)
}

fn follow_address(
    view: &WebView,
    on_page: PageHandler,
) {
    view.webview().connect_uri_notify(move |page| {
        report_move(&on_page, page.uri().map(String::from));
    });
}

fn report_move(
    on_page: &PageHandler,
    uri: Option<String>,
) {
    if let Some(url) = uri {
        on_page(PageEvent::Moved(url));
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Mutex;

    use super::*;

    #[test]
    fn only_the_keys_that_follow_a_link_count_as_a_press() {
        assert!(activates(keys::Return));
        assert!(activates(keys::space));
        assert!(!activates(keys::a));
    }

    #[test]
    fn a_new_address_is_reported_and_a_page_without_one_says_nothing() {
        let heard = Arc::new(Mutex::new(Vec::new()));
        let kept = Arc::clone(&heard);
        let on_page: PageHandler =
            Arc::new(move |event| kept.lock().map(|mut heard| heard.push(event)).is_ok());
        report_move(&on_page, None);
        report_move(&on_page, Some("https://a.test/next".into()));
        let reported = heard.lock().unwrap().clone();
        assert_eq!(
            reported,
            [PageEvent::Moved("https://a.test/next".into())],
            "only the address"
        );
    }
}
