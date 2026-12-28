mod element_id;
mod field;
mod fields;
mod icon_stem;
mod pane_width;
pub(crate) mod spacing;

pub(crate) use element_id::element_id;
pub(crate) use field::Field;
pub(crate) use fields::Fields;
pub(crate) use icon_stem::{icon_named, rail_icon};
pub(crate) use pane_width::{COLUMN, PaneWidth};

use std::rc::Rc;

use gpui::{Entity, FocusHandle, Pixels, ScrollHandle};
use settings::RecordBackend;
use ui::TextInput;

use crate::interaction::Lift;
use crate::interaction::Sink;
use crate::interaction::WebviewHost;

#[derive(Clone, Copy)]
pub(crate) struct Frame<'a> {
    pub(crate) state: &'a settings::State,
    pub(crate) sink: &'a Sink,
    pub(crate) fields: &'a Fields,
    pub(crate) records: &'a dyn RecordBackend,
    pub(crate) focus: &'a FocusHandle,
    pub(crate) scroll: &'a ScrollHandle,
    pub(crate) lift: Option<&'a Lift>,
    pub(crate) width: PaneWidth,
    pub(crate) room: Pixels,
    pub(crate) search: &'a Entity<TextInput>,
    pub(crate) webviews: Option<&'a Rc<dyn WebviewHost>>,
}
