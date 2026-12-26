#![cfg(test)]

use crate::panes::surface::editor::document::editor_panes::load::follow::arrival::Arrival;

#[derive(Debug, PartialEq, Eq)]
pub(super) struct SeenTarget {
    pub(super) file: Option<String>,
    pub(super) arrival: Arrival,
    pub(super) line: Option<u32>,
}
