pub(crate) mod ground;
pub(crate) mod looks;
pub(crate) mod window_look;

use webview::{Bounds, ParentWindow};

use crate::pane_host::reconcile::focus::overlays::Overlays;
use crate::pane_host::reconcile::pane_window::window_look::WindowLook;
use crate::pane_host::reconcile::visible_pane::VisiblePane;

#[derive(Debug, Clone, PartialEq)]
pub struct PaneWindow {
    pub parent: ParentWindow,
    pub visible: Vec<VisiblePane>,
    pub overlays: Overlays,
    pub look: WindowLook,
    pub waiting: Option<Bounds>,
}

impl PaneWindow {
    #[must_use]
    pub fn new(
        parent: ParentWindow,
        visible: Vec<VisiblePane>,
    ) -> Self {
        Self {
            parent,
            visible,
            overlays: Overlays::default(),
            look: WindowLook::default(),
            waiting: None,
        }
    }

    #[must_use]
    pub fn with_overlays(
        mut self,
        overlays: Overlays,
    ) -> Self {
        self.overlays = overlays;
        self
    }

    #[must_use]
    pub fn with_look(
        mut self,
        look: WindowLook,
    ) -> Self {
        self.look = look;
        self
    }

    #[must_use]
    pub fn with_waiting(
        mut self,
        waiting: Bounds,
    ) -> Self {
        self.waiting = Some(waiting);
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::pane_host::reconcile::Covered;

    #[test]
    fn a_new_window_shows_its_panes_uncovered_until_told_its_look_and_overlays() {
        let bare = PaneWindow::new(ParentWindow::X11(2), Vec::new());
        assert_eq!(
            (&bare.overlays, &bare.look),
            (&Overlays::default(), &WindowLook::default())
        );
        let covered = Overlays {
            covered: Covered::Everything,
            ..Overlays::default()
        };
        let dressed = bare.with_overlays(covered.clone());
        assert_eq!(dressed.overlays, covered);
    }
}
