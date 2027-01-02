use std::fmt;

use crate::ios::ask::page_load::PageLoad;

pub struct OnLoad(Box<dyn Fn(PageLoad)>);

impl OnLoad {
    pub fn new(hear: impl Fn(PageLoad) + 'static) -> Self {
        Self(Box::new(hear))
    }

    pub(super) fn tell(
        &self,
        load: PageLoad,
    ) {
        (self.0)(load);
    }
}

impl fmt::Debug for OnLoad {
    fn fmt(
        &self,
        formatter: &mut fmt::Formatter<'_>,
    ) -> fmt::Result {
        formatter.write_str("OnLoad")
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use super::*;

    #[test]
    fn every_step_of_a_load_is_told() {
        let heard = Rc::new(RefCell::new(Vec::new()));
        let log = Rc::clone(&heard);
        let on_load = OnLoad::new(move |load| log.borrow_mut().push(load));
        let steps = [
            PageLoad::Begun("https://a.test/".to_owned()),
            PageLoad::Failed("The request timed out.".to_owned()),
        ];
        for step in &steps {
            on_load.tell(step.clone());
        }
        assert_eq!(*heard.borrow(), steps);
    }
}
