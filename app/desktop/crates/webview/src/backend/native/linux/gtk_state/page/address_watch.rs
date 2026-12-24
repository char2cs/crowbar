use webkit2gtk::WebViewExt as _;
use wry::{WebView, WebViewExtUnix as _};

use crate::hosted_page::view::{PageEvent, PageHandler};

pub(in super::super) fn follow_address(
    view: &WebView,
    on_page: Option<PageHandler>,
) {
    let Some(on_page) = on_page else {
        return;
    };
    view.webview().connect_uri_notify(move |page| {
        let Some(url) = page.uri() else {
            return;
        };
        on_page(PageEvent::Moved(url.into()));
    });
}
