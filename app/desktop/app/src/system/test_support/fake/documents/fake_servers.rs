use std::rc::Rc;

use serde_json::Value;

use crate::panes::surface::editor::chat::chat_servers::ChatServers;
use crate::system::test_support::fake::documents::fake_server::{FakeServer, Told};

#[derive(Default, Clone)]
pub(crate) struct FakeServers {
    told: Told,
}

impl FakeServers {
    pub(crate) fn servers(&self) -> ChatServers {
        let told = Rc::clone(&self.told);
        Rc::new(move |chat| FakeServer::of(chat, &told))
    }

    pub(crate) fn told(&self) -> Vec<(String, &'static str, Value)> {
        self.told.borrow().clone()
    }
}
