use std::rc::Rc;

use gpui::{AnyView, Entity};

use crate::page::levels::Levels;
use crate::web::web_page::WebPage;

#[derive(Debug, Clone, Default)]
pub enum Body {
    #[default]
    Empty,
    View(AnyView),
    Levels(Rc<dyn Levels>),
    Web(Entity<WebPage>),
}
