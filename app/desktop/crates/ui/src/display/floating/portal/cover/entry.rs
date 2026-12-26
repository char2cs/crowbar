use std::rc::Rc;

use gpui::{App, Bounds, Pixels, Window};

use crate::display::floating::portal::float::Float;

pub(crate) type Away = Rc<dyn Fn(&mut Window, &mut App)>;

pub(crate) struct Entry {
    pub(crate) float: Float,
    pub(crate) cards: Vec<Bounds<Pixels>>,
    pub(crate) away: Option<Away>,
}
