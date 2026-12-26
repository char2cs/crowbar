pub(super) struct Asked {
    pub(super) chat: String,
    pub(super) client: daemonapi::Client,
    pub(super) first: bool,
    pub(super) open: Vec<String>,
}
