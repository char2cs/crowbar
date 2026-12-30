use gpui::{AnyView, Entity};

use crate::web::web_page::WebPage;

#[derive(Debug, Clone, Default)]
pub enum Body {
    #[default]
    Empty,
    View(AnyView),
    Web(Entity<WebPage>),
}
