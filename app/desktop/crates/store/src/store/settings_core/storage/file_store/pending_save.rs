use std::collections::BTreeMap;

use settings::Value;

use crate::model::live::Asked;

pub(crate) type Save = (BTreeMap<String, Value>, Option<Asked>);

#[derive(Debug, Default)]
pub(crate) struct PendingSave {
    pub(crate) latest: Option<Save>,
    pub(crate) writing: bool,
    pub(crate) closed: bool,
}
