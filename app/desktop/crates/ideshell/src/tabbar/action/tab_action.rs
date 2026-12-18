use std::rc::Rc;

use gpui::{App, Window};

pub type TabAction = Rc<dyn Fn(&mut Window, &mut App)>;
