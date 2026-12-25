use std::collections::HashSet;

use gpui::WeakEntity;
use sidebar::RowId;

use super::frame::Frame;
use crate::panels::ReasonFit;
use crate::sidebar::{RowHandler, Sidebar};

pub(super) type Layout<'a> = (&'a RowHandler, f32, &'a WeakEntity<Sidebar>);

pub(super) struct Pass<'a> {
    pub(super) frame: &'a Frame,
    pub(super) layout: Layout<'a>,
    pub(super) seen: HashSet<RowId>,
    pub(super) pitch: f32,
    pub(super) fit: ReasonFit,
}
