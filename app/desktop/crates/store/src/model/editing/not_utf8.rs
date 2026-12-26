#[derive(Debug, thiserror::Error)]
#[error("this file is not UTF-8 text")]
pub(crate) struct NotUtf8 {
    pub(crate) shown: String,
}
