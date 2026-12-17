use std::collections::BTreeMap;

use gpui::App;
use layout::TabId;
use sidebar::DockSide;
use sidebarview::Sidebar;

use pip::Pip;

pub(crate) mod pip;
mod pip_chrome;
mod pip_events;
mod pip_layers;
mod pip_opening;
mod pip_options;
pub(crate) use pip_options::WindowSpot;

mod pip_parts;
mod pip_seat;
mod pip_sync;
mod pip_theme;
mod pip_window;
#[cfg(test)]
pub(crate) mod test_support;

#[derive(Default)]
pub(crate) struct Pips(BTreeMap<TabId, Pip>);

impl Pips {
    pub(crate) fn data_changed(
        &self,
        cx: &mut App,
    ) {
        for pip in self.0.values() {
            pip.sidebar.update(cx, Sidebar::data_changed);
        }
    }

    pub(crate) fn dock_to(
        &self,
        side: DockSide,
        cx: &mut App,
    ) {
        for pip in self.0.values() {
            pip.sidebar
                .update(cx, |sidebar, cx| sidebar.dock_to(side, cx));
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use test_support::{float, tabs, with_two_tabs};

    use super::*;

    #[gpui::test]
    fn only_a_floating_tab_has_a_window_of_its_own(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let [floated, docked] = [tabs(&opened)[0], tabs(&opened)[1]];
        let _pip = float(&mut opened, floated);
        let windows = opened.shell.read_with(&opened.window, |shell, _| {
            [floated, docked].map(|tab| shell.pane_area.pips.0.contains_key(&tab))
        });
        assert_eq!(windows, [true, false]);
    }
}
