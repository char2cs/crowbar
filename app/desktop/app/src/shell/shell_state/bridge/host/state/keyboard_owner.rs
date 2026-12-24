use panehost::{Keyboard, VisiblePane};

#[derive(Debug, Default)]
pub(crate) struct KeyboardOwner {
    held: Keyboard,
    pressing: bool,
    lent: Keyboard,
}

impl KeyboardOwner {
    pub(crate) fn held(&self) -> Keyboard {
        self.held.clone()
    }

    pub(crate) fn press_page(
        &mut self,
        page: Keyboard,
    ) {
        self.lent = page.clone();
        self.held = page;
        self.pressing = false;
    }

    pub(crate) fn yield_to_pane(&mut self) {
        let rests_in_panel = !self.pressing && matches!(self.held, Keyboard::Panel(_));
        if !rests_in_panel {
            self.give_to_pane();
        }
    }

    pub(crate) fn leave_unshown_panel<'a>(
        &mut self,
        mut shown: impl Iterator<Item = &'a VisiblePane>,
    ) {
        let Keyboard::Panel(panel) = &self.held else {
            return;
        };
        if shown.all(|visible| visible.pane != *panel) {
            self.held = Keyboard::Pane;
        }
    }

    pub(crate) fn give_to_pane(&mut self) {
        self.held = Keyboard::Pane;
        self.pressing = false;
    }

    pub(crate) fn keep_in_shell(&mut self) {
        self.held = Keyboard::Shell;
        self.pressing = false;
    }

    pub(crate) fn press(&mut self) {
        self.pressing = true;
    }

    pub(crate) fn is_pressed(&self) -> bool {
        self.pressing
    }

    pub(crate) fn release(&mut self) {
        if std::mem::take(&mut self.pressing) {
            self.held = Keyboard::Shell;
        }
    }

    pub(crate) fn undo_press(&mut self) {
        self.pressing = false;
    }

    pub(crate) fn lend(&mut self) {
        self.lent = std::mem::replace(&mut self.held, Keyboard::Shell);
    }

    pub(crate) fn take_back(&mut self) {
        if self.lent != Keyboard::Shell {
            self.held = self.lent.clone();
            self.pressing = false;
        }
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use super::*;

    type Case = (&'static str, &'static [fn(&mut KeyboardOwner)], Keyboard);

    const CASES: &[Case] = &[
        ("lent from a page", &[KeyboardOwner::lend], Keyboard::Shell),
        (
            "and returned",
            &[KeyboardOwner::lend, KeyboardOwner::take_back],
            Keyboard::Pane,
        ),
        (
            "lent from the shell stays there",
            &[
                KeyboardOwner::press,
                KeyboardOwner::release,
                KeyboardOwner::lend,
                KeyboardOwner::take_back,
            ],
            Keyboard::Shell,
        ),
        (
            "a press held down takes nothing yet",
            &[KeyboardOwner::press],
            Keyboard::Pane,
        ),
        (
            "a released press takes it",
            &[KeyboardOwner::press, KeyboardOwner::release],
            Keyboard::Shell,
        ),
        (
            "a press that selects a pane never takes it",
            &[
                KeyboardOwner::press,
                KeyboardOwner::give_to_pane,
                KeyboardOwner::release,
            ],
            Keyboard::Pane,
        ),
        (
            "a press that only summons is undone",
            &[
                KeyboardOwner::press,
                KeyboardOwner::undo_press,
                KeyboardOwner::lend,
                KeyboardOwner::press,
                KeyboardOwner::take_back,
            ],
            Keyboard::Pane,
        ),
        (
            "a page pressed while it was lent keeps it",
            &[
                |owner| owner.press_page(Keyboard::Panel(PaneId::new("panel").unwrap())),
                KeyboardOwner::lend,
                |owner| owner.press_page(Keyboard::Pane),
                KeyboardOwner::take_back,
            ],
            Keyboard::Pane,
        ),
    ];

    fn after(
        mut owner: KeyboardOwner,
        step: fn(&mut KeyboardOwner),
    ) -> KeyboardOwner {
        step(&mut owner);
        owner
    }

    #[test]
    fn a_borrowed_keyboard_returns_to_whoever_had_it() {
        for (name, moves, wanted) in CASES {
            let owner = moves.iter().copied().fold(KeyboardOwner::default(), after);
            assert_eq!(owner.held(), *wanted, "{name}");
        }
    }
}
