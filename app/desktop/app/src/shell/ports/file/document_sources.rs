use std::rc::Rc;

use editorview::SharedSource;

pub(crate) type DocumentSources = Rc<dyn Fn(&store::Store) -> SharedSource>;
