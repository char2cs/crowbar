use std::rc::Rc;

use serde_json::Value;

use crate::panes::chat::chat_servers::ChatServers;
use crate::panes::fake::fake_server::{FakeServer, Told};

#[derive(Default, Clone)]
pub struct FakeServers {
    told: Told,
}

impl FakeServers {
    pub fn servers(&self) -> ChatServers {
        let told = Rc::clone(&self.told);
        Rc::new(move |chat| FakeServer::of(chat, &told))
    }

    pub fn told(&self) -> Vec<(String, &'static str, Value)> {
        self.told.borrow().clone()
    }
}

ui::opaque_debug!(FakeServers);

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    #[gpui::test]
    fn each_chat_s_server_tells_what_it_was_sent(cx: &mut TestAppContext) {
        let servers = FakeServers::default();
        let one = servers.servers()("c1");
        cx.update(|cx| one.post("open", Value::Null, cx)).detach();
        assert_eq!(servers.told(), [("c1".to_owned(), "open", Value::Null)]);
    }
}
