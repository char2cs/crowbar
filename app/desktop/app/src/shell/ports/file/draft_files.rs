use std::rc::Rc;

pub(crate) type DraftFiles = Rc<dyn Fn() -> Box<dyn editor::DraftFile>>;
