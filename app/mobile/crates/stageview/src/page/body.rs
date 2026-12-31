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
    Around(AnyView, Entity<WebPage>),
}

impl Body {
    pub(crate) fn web(&self) -> Option<&Entity<WebPage>> {
        match self {
            Self::Web(page) | Self::Around(_, page) => Some(page),
            Self::Empty | Self::View(_) | Self::Levels(_) => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, TestAppContext};

    use super::*;
    use crate::test_support::web::web;

    #[gpui::test]
    fn a_page_is_a_web_page_or_has_one_in_it_or_none(cx: &mut TestAppContext) {
        let page = cx.new(|_| WebPage::new(web()));
        let around = Body::Around(page.clone().into(), page.clone());
        let cases = [
            (Body::Empty, None),
            (Body::View(page.clone().into()), None),
            (Body::Web(page.clone()), Some(&page)),
            (around, Some(&page)),
        ];
        for (body, want) in cases {
            assert_eq!(body.web(), want, "{body:?}");
        }
    }
}
