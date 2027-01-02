use backdrop::Backdrop;
use gpui::{App, AppContext as _, Context, Entity, Pixels};
use gradient::{Conditions, SpaceTheme};
use stage::Page;
use ui::Surface;
use webview::KeyboardMotion;

use crate::page::drawing::ground::surface_of;
use crate::page::filling::Filling;
use crate::web::web_page::WebPage;

pub(crate) struct Filled {
    pub(crate) filling: Filling,
    pub(crate) ground: Option<Entity<Backdrop>>,
}

fn worn(
    (theme, conditions): (&SpaceTheme, Conditions),
    cx: &mut Context<'_, Backdrop>,
) -> Backdrop {
    let mut ground = Backdrop::default();
    ground.show(theme, conditions, cx);
    ground
}

impl Filled {
    pub(crate) fn empty(
        page: Page,
        look: (&SpaceTheme, Conditions),
        cx: &mut App,
    ) -> Self {
        let wears_the_space = surface_of(page) == Surface::Ground;
        let ground = wears_the_space.then(|| cx.new(|cx| worn(look, cx)));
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
        let slot = cx.update(|cx| Filled::empty(Page::Thread, (&theme, look), cx));
        assert!(slot.filling.header.is_none());
        assert!(matches!(slot.filling.body, Body::Empty));
    }
}
