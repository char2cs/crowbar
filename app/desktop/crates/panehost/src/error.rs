use protocol::PaneTypeId;
use thiserror::Error;

#[derive(Debug, Error)]
#[non_exhaustive]
pub enum Error {
    #[error("not the address of a page: {0}")]
    Address(#[from] browser::Error),
    #[error("pane type {0} is already registered")]
    DuplicateType(PaneTypeId),
    #[error("invalid frame from pane: {0}")]
    Frame(#[from] protocol::Error),
    #[error("the layout refused a command: {0}")]
    Layout(#[from] layout::Error),
    #[error("pane {0} is not shown")]
    NotShown(protocol::PaneId),
    #[error("no random bytes for a web view token: {0}")]
    Random(#[from] getrandom::Error),
    #[error("web view error: {0}")]
    WebView(#[from] webview::Error),
}

pub type Result<T> = std::result::Result<T, Error>;
