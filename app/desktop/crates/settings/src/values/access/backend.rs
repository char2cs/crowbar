use crate::values::access::Follow;
use crate::values::access::Read;
use crate::values::access::Write;

pub trait Backend: Read + Write + Follow {}

impl<T: Read + Write + Follow> Backend for T {}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use super::*;
    use crate::state::records::FakeBackend;
    use crate::values::entry::Key;
    use crate::values::entry::Value;

    #[test]
    fn a_backend_is_usable_behind_the_trait_object() {
        let backend: Rc<dyn Backend> = Rc::new(FakeBackend::default());
        let seen = Rc::new(RefCell::new(Vec::new()));
        let sink = Rc::clone(&seen);
        let subscription = backend.subscribe(Rc::new(move |change| {
            sink.borrow_mut().push(change.clone());
        }));
        let key = Key::new("wordWrap");
        backend.set(&key, Value::Bool(true)).unwrap();
        assert_eq!(backend.get(&key), Some(Value::Bool(true)));
        assert_eq!(seen.borrow().len(), 1);
        drop(subscription);
        backend.set(&key, Value::Bool(false)).unwrap();
        assert_eq!(seen.borrow().len(), 1);
    }
}
