#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub(crate) struct SettingScope {
    pub(crate) engine: String,
    pub(crate) space: Option<String>,
}
