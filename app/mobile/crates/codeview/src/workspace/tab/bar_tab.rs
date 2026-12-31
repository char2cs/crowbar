use ideshell::TabLook;

use crate::workspace::tab::shown::Shown;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct BarTab {
    pub(crate) what: Shown,
    pub(crate) look: TabLook,
}
