use std::cell::{Cell, RefCell};

use gradient::Rgb;

use crate::shell::ports::color_chooser::ColorChooser;

#[derive(Debug)]
pub(crate) struct CannedColors {
    answer: Rgb,
    asked: RefCell<Vec<Rgb>>,
    dismissed: Cell<usize>,
}

impl CannedColors {
    pub(crate) fn answering(answer: Rgb) -> Self {
        Self {
            answer,
            asked: RefCell::default(),
            dismissed: Cell::default(),
        }
    }

    pub(crate) fn asked(&self) -> Vec<Rgb> {
        self.asked.borrow().clone()
    }

    pub(crate) fn dismissed(&self) -> usize {
        self.dismissed.get()
    }
}

impl ColorChooser for CannedColors {
    fn choose(
        &self,
        initial: Rgb,
        picked: async_channel::Sender<Rgb>,
    ) {
        self.asked.borrow_mut().push(initial);
        picked.try_send(self.answer).expect("the editor listens");
    }

    fn dismiss(&self) {
        self.dismissed.set(self.dismissed.get() + 1);
    }
}
