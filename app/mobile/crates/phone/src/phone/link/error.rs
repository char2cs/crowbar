use thiserror::Error as ThisError;

#[derive(Debug, ThisError)]
pub enum Error {
    #[error("the runtime did not start: {0}")]
    Runtime(#[from] std::io::Error),
    #[error("the hosts of this phone could not be read: {0}")]
    Transport(#[from] transport::Error),
    #[error("the notes about the hosts could not be read: {0}")]
    Store(#[from] store::Error),
    #[error("the pages can't be shown: {0}")]
    Pages(#[from] panehost::Error),
    #[error("no web view opens here: {0}")]
    WebView(#[from] webview::Error),
}

pub type Result<T> = std::result::Result<T, Error>;
