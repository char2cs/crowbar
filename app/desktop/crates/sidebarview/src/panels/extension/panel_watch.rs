use gpui::{App, Bounds, Entity, Pixels, Window};

use crate::panels::extension::panel_bounds::PanelBounds;
use crate::sidebar::{Event, Sidebar};

pub(crate) struct PanelWatch {
    bounds: PanelBounds,
    sidebar: Entity<Sidebar>,
}

impl PanelWatch {
    pub(crate) fn new(
        bounds: PanelBounds,
        sidebar: Entity<Sidebar>,
    ) -> Self {
        Self { bounds, sidebar }
    }

    pub(crate) fn place(
        &self,
        area: Bounds<Pixels>,
        window: &mut Window,
        cx: &mut App,
    ) {
        if !self.bounds.place(area) {
            return;
        }
        let sidebar = self.sidebar.clone();
        window.defer(cx, move |_, cx| {
            sidebar.update(cx, |_, cx| cx.emit(Event::PanelPlaced));
        });
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use sidebar::{ExtensionPanel, Mode, PanelEntry};

    use super::*;
    use crate::test_support::prelude::*;

    fn count(
        placed: &Cell<u32>,
        event: &Event,
    ) {
        placed.set(placed.get() + u32::from(*event == Event::PanelPlaced));
    }

    #[gpui::test]
    fn painting_the_slot_announces_it_once_and_again_only_when_it_moves(cx: &mut TestAppContext) {
        let panel = ExtensionPanel::new("git", "changes");
        let data = DemoShell::reference().with_panels(vec![PanelEntry::new(
            panel.clone(),
            "Changes",
            "git-branch",
            "ui/changes.html",
        )]);
        let (_, sidebar, cx) = open(cx, data);
        let placed = Rc::new(Cell::new(0));
        let seen = Rc::clone(&placed);
        let _subscription = cx
            .update(|_, cx| cx.subscribe(&sidebar, move |_, event: &Event, _| count(&seen, event)));
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Extension(panel), cx));
        cx.run_until_parked();
        assert_eq!(placed.get(), 1);
        cx.run_until_parked();
        assert_eq!(placed.get(), 1);
    }
}
