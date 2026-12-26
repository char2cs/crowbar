use webview::{Color, ParentWindow, Placement};

pub(crate) const BLANK_URL: &str = "about:blank";

#[derive(Debug, Clone)]
pub(crate) struct Request {
    pub(crate) parent: ParentWindow,
    pub(crate) kind: webview::Kind,
    pub(crate) placement: Placement,
    pub(crate) background: Option<Color>,
}
