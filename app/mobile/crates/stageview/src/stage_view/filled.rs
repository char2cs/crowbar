use backdrop::Backdrop;
use gpui::{App, AppContext as _, Entity, Pixels};
use gradient::{Conditions, SpaceTheme};
use webview::KeyboardMotion;

use crate::page::filling::Filling;
use crate::web::web_page::WebPage;

pub(crate) struct Filled {
    pub(crate) filling: Filling,
    pub(crate) ground: Entity<Backdrop>,
}

impl Filled {
    pub(crate) fn empty(
        (theme, conditions): (&SpaceTheme, Conditions),
        cx: &mut App,
    ) -> Self {
        let ground = cx.new(|cx| {
            let mut ground = Backdrop::default();
            ground.show(theme, conditions, cx);
            ground
        });
        Self {
            filling: Filling::default(),
            ground,
        }
    }

    pub(crate) fn rise(
        &self,
        covered: Pixels,
        motion: KeyboardMotion,
        cx: &mut App,
    ) {
        if let Some(page) = self.filling.body.web() {
            page.update(cx, |page, cx| page.rise(covered, motion, cx));
        }
    }

    pub(crate) fn hide_web(
        &self,
        cx: &mut App,
    ) {
        if let Some(page) = self.filling.body.web() {
            page.update(cx, WebPage::hide);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use gradient::{Backing, Scheme};

    use super::*;
    use crate::page::body::Body;

    #[gpui::test]
    fn a_slot_nobody_filled_has_a_ground_and_nothing_on_it(cx: &mut TestAppContext) {
        let theme = SpaceTheme::default();
        let look = Conditions::new(Scheme::Dark, Backing::Opaque);
        let slot = cx.update(|cx| Filled::empty((&theme, look), cx));
        assert!(slot.filling.header.is_none());
        assert!(matches!(slot.filling.body, Body::Empty));
    }
}
