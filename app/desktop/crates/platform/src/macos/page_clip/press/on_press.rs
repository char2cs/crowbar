use std::fmt;

pub struct OnPress(Box<dyn Fn()>);

impl OnPress {
    pub fn new(press: impl Fn() + 'static) -> Self {
        Self(Box::new(press))
    }

    pub fn press(&self) {
        (self.0)();
    }
}

impl fmt::Debug for OnPress {
    fn fmt(
        &self,
        formatter: &mut fmt::Formatter<'_>,
    ) -> fmt::Result {
        formatter.write_str("OnPress")
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use super::*;

    #[test]
    fn every_press_runs_what_it_was_made_with() {
        let heard = Rc::new(Cell::new(0));
        let counted = Rc::clone(&heard);
        let on_press = OnPress::new(move || counted.set(counted.get() + 1));
        on_press.press();
        on_press.press();
        assert_eq!(heard.get(), 2);
    }
}
