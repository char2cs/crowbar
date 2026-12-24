use webview::ParentWindow;

use crate::pane_host::reconcile::pane_window::window_look::WindowLook;

#[derive(Debug, Default)]
pub(crate) struct Looks {
    worn: Vec<(ParentWindow, WindowLook)>,
}

impl Looks {
    pub(crate) fn of(
        &self,
        parent: ParentWindow,
    ) -> WindowLook {
        self.worn
            .iter()
            .find(|(window, _)| *window == parent)
            .map_or_else(WindowLook::default, |(_, look)| look.clone())
    }

    pub(crate) fn wear(
        &mut self,
        parent: ParentWindow,
        look: WindowLook,
    ) -> WindowLook {
        let before = self.of(parent);
        self.worn.retain(|(window, _)| *window != parent);
        self.worn.push((parent, look));
        before
    }

    pub(crate) fn keep_only(
        &mut self,
        listed: &[ParentWindow],
    ) {
        self.worn.retain(|(window, _)| listed.contains(window));
    }
}

#[cfg(test)]
mod tests {
    use webview::Color;

    use super::*;

    fn painted(shade: u8) -> WindowLook {
        let background = Color {
            red: shade,
            green: shade,
            blue: shade,
            alpha: 255,
        };
        WindowLook {
            background: Some(background),
            ..WindowLook::default()
        }
    }

    #[test]
    fn each_window_wears_its_own_look_until_it_is_no_longer_listed() {
        let (main, floating) = (ParentWindow::X11(1), ParentWindow::X11(2));
        let mut looks = Looks::default();
        assert_eq!(looks.wear(main, painted(1)), WindowLook::default(), "new");
        looks.wear(floating, painted(2));
        assert_eq!(looks.wear(main, painted(3)), painted(1), "the look it wore");
        assert_eq!(
            (looks.of(main), looks.of(floating)),
            (painted(3), painted(2))
        );
        looks.keep_only(&[main]);
        assert_eq!(looks.of(floating), WindowLook::default(), "forgotten");
    }
}
