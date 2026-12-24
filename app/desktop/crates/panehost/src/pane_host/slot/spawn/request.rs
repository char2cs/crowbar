use webview::{ParentWindow, Placement};

use crate::catalog::Surface;

pub(crate) const BLANK_URL: &str = "about:blank";

#[derive(Debug, Clone)]
pub(crate) struct Request {
    pub(crate) parent: ParentWindow,
    pub(crate) kind: webview::Kind,
    pub(crate) placement: Placement,
    pub(crate) surface: Option<Surface>,
}
