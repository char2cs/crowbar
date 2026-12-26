use std::rc::Rc;

use crate::panes::surface::editor::document::document_source::SharedSource;

pub(crate) type DocumentSources = Rc<dyn Fn(&store::Store) -> SharedSource>;
