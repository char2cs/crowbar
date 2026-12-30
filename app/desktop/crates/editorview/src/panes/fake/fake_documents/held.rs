use store::FileDone;

pub(super) struct Held {
    pub(super) done: FileDone<Option<String>>,
    pub(super) version: Option<String>,
    pub(super) path: String,
    pub(super) before: Option<Result<String, u16>>,
}
