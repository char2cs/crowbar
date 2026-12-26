#![cfg(test)]

#[derive(Debug, Clone, Copy)]
pub(super) struct ListedPane {
    pub(super) id: &'static str,
    pub(super) type_id: &'static str,
    pub(super) thread: &'static str,
}
