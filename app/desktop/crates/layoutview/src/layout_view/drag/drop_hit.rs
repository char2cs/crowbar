use std::time::Instant;

use layout::{DragSubject, PaneSlot};

#[derive(Clone, Copy)]
pub(crate) struct DropHit<'a> {
    pub(crate) subject: &'a DragSubject,
    pub(crate) point: (f32, f32),
    pub(crate) slots: &'a [PaneSlot],
    pub(crate) now: Instant,
}
