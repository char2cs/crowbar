use std::rc::Rc;

use gpui::App;

pub(crate) type Quit = Rc<dyn Fn(&App)>;
