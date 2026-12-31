use std::rc::Rc;

use gpui::{Edges, Pixels, Window};

pub type SafeArea = Rc<dyn Fn(&Window) -> Edges<Pixels>>;
