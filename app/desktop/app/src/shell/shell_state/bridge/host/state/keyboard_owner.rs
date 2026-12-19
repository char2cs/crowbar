use panehost::Keyboard;

#[derive(Debug, Default)]
pub(crate) struct KeyboardOwner {
    held: Keyboard,
    pressing: bool,
    lent: Keyboard,
}

impl KeyboardOwner {
    pub(crate) fn held(&self) -> Keyboard {
        self.held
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
        if self.lent == Keyboard::Pane {
            self.give_to_pane();
        }
    }
}

#[cfg(test)]
mod tests {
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
        for &(name, moves, wanted) in CASES {
            let owner = moves.iter().copied().fold(KeyboardOwner::default(), after);
            assert_eq!(owner.held(), wanted, "{name}");
        }
    }
}
