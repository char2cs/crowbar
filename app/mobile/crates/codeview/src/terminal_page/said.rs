use sheet::Button;

use crate::workspace::question::edit::Edit;

#[derive(Debug, Clone)]
pub(crate) enum Said {
    Keys(Vec<Button>),
    Left,
    LookUp(String),
    Held { at: (f32, f32), offered: Vec<Edit> },
}
