use tauri::http;

#[derive(Debug, PartialEq, Eq)]
pub(crate) enum Verdict {
    Page(Option<http::HeaderValue>),
    Frame,
    Refused(Option<http::HeaderValue>),
}
