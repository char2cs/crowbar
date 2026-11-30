use panehost::Keyboard;

#[derive(Debug, Default)]
pub(crate) struct KeyboardOwner {
    held: Keyboard,
    pressed_off: Keyboard,
    lent: Keyboard,
}

impl KeyboardOwner {
    pub(crate) fn held(&self) -> Keyboard {
        self.held
    }

    pub(crate) fn give_to_pane(&mut self) {
        self.held = Keyboard::Pane;
    }

    pub(crate) fn keep_in_shell(&mut self) {
        self.held = Keyboard::Shell;
    }

    pub(crate) fn press(&mut self) {
        self.pressed_off = std::mem::replace(&mut self.held, Keyboard::Shell);
    }

    pub(crate) fn undo_press(&mut self) {
        self.held = self.pressed_off;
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
                KeyboardOwner::lend,
                KeyboardOwner::take_back,
            ],
            Keyboard::Shell,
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
