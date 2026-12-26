use layout::{Command, Layout, Tab, TabId};
use panehost::PaneWindow;

use crate::shell::shell_state::ShellState;

pub(crate) type FloatingWindows = Vec<(TabId, PaneWindow)>;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub(crate) enum Seat {
    #[default]
    Main,
    Pinned(TabId),
}

impl Seat {
    pub(crate) fn pinned_in(
        self,
        layout: &Layout,
    ) -> Option<TabId> {
        match self {
            Self::Pinned(tab) if layout.is_floating(tab) => Some(tab),
            _ => None,
        }
    }
}

impl ShellState {
    pub(crate) fn seat(&self) -> Seat {
        match self.seat.pinned_in(self.history.layout()) {
            Some(tab) => Seat::Pinned(tab),
            None => Seat::Main,
        }
    }

    pub(crate) fn take_seat(
        &mut self,
        seat: Seat,
    ) {
        self.seat = seat;
    }

    pub(crate) fn showing(&self) -> Option<&Tab> {
        self.showing_in(self.seat)
    }

    pub(crate) fn showing_in(
        &self,
        seat: Seat,
    ) -> Option<&Tab> {
        let layout = self.history.layout();
        match seat.pinned_in(layout) {
            Some(tab) => layout.tab(tab),
            None => self.docked_showing(),
        }
    }

    pub(crate) fn reveal(
        &mut self,
        seat: Seat,
    ) {
        if seat == Seat::Main {
            self.seat = Seat::Main;
        }
        self.revealed.push(seat);
    }

    pub(crate) fn docked_showing(&self) -> Option<&Tab> {
        self.history.layout().showing(&self.space.active())
    }

    pub(crate) fn take_revealed(&mut self) -> Vec<Seat> {
        std::mem::take(&mut self.revealed)
    }

    pub(crate) fn note_reveal(
        &mut self,
        command: &Command,
    ) {
        let layout = self.history.layout();
        let pinned = self.seat.pinned_in(layout).is_some();
        let revealed = match command {
            Command::ActivateTab { tab } if layout.is_floating(*tab) => Seat::Pinned(*tab),
            Command::ActivateTab { .. } | Command::AddTab { .. } if pinned => Seat::Main,
            Command::DockTab { tab } if layout.is_floating(*tab) => Seat::Main,
            _ => return,
        };
        self.reveal(revealed);
    }

    pub(crate) fn key_window(
        &self,
        main: PaneWindow,
        mut floating: FloatingWindows,
    ) -> (PaneWindow, Vec<PaneWindow>) {
        let pinned = self.seat.pinned_in(self.history.layout());
        let at = pinned.and_then(|pinned| floating.iter().position(|(tab, _)| *tab == pinned));
        let Some(at) = at else {
            return (
                main,
                floating.into_iter().map(|(_, window)| window).collect(),
            );
        };
        let (_, key) = floating.remove(at);
        let rest = floating.into_iter().map(|(_, window)| window);
        (key, std::iter::once(main).chain(rest).collect())
    }
}

#[cfg(test)]
mod tests {
    use layout::{Command, Tab};

    use super::*;
    use crate::system::test_support::{ShellRig, open_chat, shell_rig};

    fn two_tabs_one_floating() -> (ShellRig, TabId, TabId) {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "c1");
        open_chat(&mut rig.shell, "c2");
        let ids: Vec<TabId> = rig.shell.layout().tabs().iter().map(Tab::id).collect();
        rig.shell.apply(vec![Command::FloatTab { tab: ids[1] }]);
        (rig, ids[0], ids[1])
    }

    #[test]
    fn the_tab_shown_is_the_one_of_the_window_with_the_keyboard() {
        let (mut rig, docked, floating) = two_tabs_one_floating();
        let shown = |rig: &ShellRig| rig.shell.showing().map(Tab::id);
        assert_eq!(shown(&rig), Some(docked), "the main window");
        rig.shell.take_seat(Seat::Pinned(floating));
        assert_eq!(shown(&rig), Some(floating), "the floating window");
        assert_eq!(rig.shell.docked_showing().map(Tab::id), Some(docked));
    }

    #[derive(Clone, Copy, Debug, PartialEq)]
    enum Window {
        Main,
        Floating,
    }

    struct Case {
        name: &'static str,
        seated: Window,
        act: fn(&mut ShellRig, TabId, TabId),
        revealed: &'static [Window],
        seat: Window,
    }

    const CASES: [Case; 4] = [
        Case {
            name: "activating a docked tab raises nothing",
            seated: Window::Main,
            act: |rig, docked, _| {
                rig.shell.apply(vec![Command::ActivateTab { tab: docked }]);
            },
            revealed: &[],
            seat: Window::Main,
        },
        Case {
            name: "activating a floating tab raises its window",
            seated: Window::Main,
            act: |rig, _, floating| {
                rig.shell
                    .apply(vec![Command::ActivateTab { tab: floating }]);
            },
            revealed: &[Window::Floating],
            seat: Window::Main,
        },
        Case {
            name: "a tab opened from a floating window raises the main one",
            seated: Window::Floating,
            act: |rig, _, _| open_chat(&mut rig.shell, "c3"),
            revealed: &[Window::Main],
            seat: Window::Main,
        },
        Case {
            name: "docking the floating tab raises the main window it lands in",
            seated: Window::Floating,
            act: |rig, _, floating| {
                rig.shell.apply(vec![Command::DockTab { tab: floating }]);
            },
            revealed: &[Window::Main],
            seat: Window::Main,
        },
    ];

    #[test]
    fn tab_commands_raise_the_window_that_shows_their_tab() {
        for case in CASES {
            let (mut rig, docked, floating) = two_tabs_one_floating();
            let seat_of = |window| match window {
                Window::Main => Seat::Main,
                Window::Floating => Seat::Pinned(floating),
            };
            rig.shell.take_seat(seat_of(case.seated));
            (case.act)(&mut rig, docked, floating);
            let revealed: Vec<Seat> = case.revealed.iter().map(|w| seat_of(*w)).collect();
            assert_eq!(rig.shell.take_revealed(), revealed, "{}", case.name);
            assert!(rig.shell.take_revealed().is_empty(), "{}: once", case.name);
            assert_eq!(rig.shell.seat(), seat_of(case.seat), "{}", case.name);
        }
    }
}
