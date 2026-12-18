use std::cell::RefCell;
use std::rc::Rc;

use gpui::{App, Task};
use serde_json::Value;

pub(super) type Told = Rc<RefCell<Vec<(String, &'static str, Value)>>>;

pub(super) struct FakeServer {
    chat: String,
    told: Told,
}

impl FakeServer {
    pub(super) fn of(
        chat: &str,
        told: &Told,
    ) -> Rc<dyn editorview::LanguageServer> {
        let (chat, told) = (chat.to_owned(), Rc::clone(told));
        Rc::new(Self { chat, told })
    }
}

impl editorview::LanguageServer for FakeServer {
    fn post(
        &self,
        verb: &'static str,
        body: Value,
        _: &mut App,
    ) -> Task<Result<Value, editorview::LspError>> {
        self.told.borrow_mut().push((self.chat.clone(), verb, body));
        Task::ready(Ok(Value::Null))
    }
}
