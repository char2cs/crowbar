use std::fmt;

pub struct OnWindow(Box<dyn Fn(String)>);

impl OnWindow {
    pub fn new(ask: impl Fn(String) + 'static) -> Self {
        Self(Box::new(ask))
    }

    pub(super) fn ask(
        &self,
        url: String,
    ) {
        (self.0)(url);
    }
}

impl fmt::Debug for OnWindow {
    fn fmt(
        &self,
        formatter: &mut fmt::Formatter<'_>,
    ) -> fmt::Result {
        formatter.write_str("OnWindow")
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use super::*;

    #[test]
    fn every_window_asked_for_is_told_with_its_address() {
        let heard = Rc::new(RefCell::new(Vec::new()));
        let log = Rc::clone(&heard);
        let on_window = OnWindow::new(move |url| log.borrow_mut().push(url));
        for url in ["https://a.test/", "https://b.test/"] {
            on_window.ask(url.to_owned());
        }
        assert_eq!(*heard.borrow(), ["https://a.test/", "https://b.test/"]);
    }
}
