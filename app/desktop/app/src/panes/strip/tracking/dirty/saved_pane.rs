#![cfg(test)]

#[derive(Debug, Clone, Copy)]
pub(super) struct SavedPane {
    pub(super) name: &'static str,
    pub(super) kind: &'static str,
    pub(super) key: &'static str,
}
