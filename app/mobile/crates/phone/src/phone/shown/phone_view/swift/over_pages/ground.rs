use gpui::{App, Window};
use sheet::{Frame, Request};

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::said::paper::Paper;

impl PhoneView {
    pub(super) fn say_the_ground_of_the_card(
        &mut self,
        page: Frame,
        window: &Window,
        cx: &App,
    ) {
        let (below, above) = self.stage.read(cx).worn();
        let paper = Paper {
            size: [page.width, page.height].map(f64::from),
            scale: window.scale_factor(),
            conditions: backdrop::conditions_of(&ui::Theme::app(cx)),
            below: below.clone(),
            above: above.cloned(),
        };
        if self.over.paper.as_ref() == Some(&paper) {
            return;
        }
        let ground = Request::RunningGround(paper.ground());
        self.ports.voice.say(&ground);
        self.over.paper = Some(paper);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sheet::{GroundFill, Request};
    use ui::{Theme, ThemeMode};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    fn colors(opened: &Opened) -> Vec<GroundFill> {
        opened.spoken.all(|said| match said {
            Request::RunningGround(ground) => Some(ground.below.fill.clone()),
            _ => None,
        })
    }

    #[gpui::test]
    fn light_and_dark_have_their_own_ground(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        for mode in [ThemeMode::Dark, ThemeMode::Light] {
            opened
                .window
                .update(|_, cx| Theme::app(cx).with_mode(mode).install(cx));
            opened.change();
            opened.settle();
        }
        let said = colors(&opened);
        assert_eq!(said.len(), 3, "{said:?}");
        assert_ne!(said[0], said[1]);
        assert_eq!(said[0], said[2]);
    }
}
