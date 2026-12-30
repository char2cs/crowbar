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
    ) -> Rc<dyn crate::LanguageServer> {
        let (chat, told) = (chat.to_owned(), Rc::clone(told));
        Rc::new(Self { chat, told })
    }
}

impl crate::LanguageServer for FakeServer {
    fn post(
        &self,
        verb: &'static str,
        body: Value,
        _: &mut App,
    ) -> Task<Result<Value, crate::LspError>> {
        self.told.borrow_mut().push((self.chat.clone(), verb, body));
        Task::ready(Ok(Value::Null))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    #[gpui::test]
    fn a_server_answers_nothing_and_remembers_the_verb(cx: &mut TestAppContext) {
        let told = Told::default();
        let server = FakeServer::of("c1", &told);
        let answer = cx.update(|cx| server.post("close", Value::Null, cx));
        assert!(answer.is_ready());
        assert_eq!(told.borrow()[0].1, "close");
    }
}
