use std::rc::Rc;

use gpui::{App, AppContext as _, Task};
use serde_json::Value;

use crate::lsp::language_server::LanguageServer;
use crate::lsp::lsp_error::LspError;
use crate::panes::chat::chat_servers::ChatServers;

pub(crate) struct ChatLanguageServer {
    servers: store::LanguageServers,
    chat: String,
}

impl ChatLanguageServer {
    pub(crate) fn per_chat(servers: store::LanguageServers) -> ChatServers {
        Rc::new(move |chat| Self::of(&servers, chat))
    }

    fn of(
        servers: &store::LanguageServers,
        chat: &str,
    ) -> Rc<dyn LanguageServer> {
        let servers = servers.clone();
        let chat = chat.to_owned();
        Rc::new(Self { servers, chat })
    }
}

impl LanguageServer for ChatLanguageServer {
    fn post(
        &self,
        verb: &'static str,
        body: Value,
        cx: &mut App,
    ) -> Task<Result<Value, LspError>> {
        let (sender, receiver) = async_channel::bounded(1);
        let done: store::FileDone<Value> = Box::new(move |answer| {
            let gone = sender.try_send(answer).is_err();
            tracing::debug!(verb, gone, "the language server answered");
        });
        self.servers.post((&self.chat, verb), body, done);
        cx.background_spawn(async move {
            let answer = receiver.recv().await;
            let answer = answer.map_err(|error| LspError(error.to_string()))?;
            answer.map_err(|error| LspError(error.to_string()))
        })
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::panes::test_support::data;

    #[gpui::test]
    fn a_pane_of_a_chat_that_is_not_loaded_hears_no_server(cx: &mut TestAppContext) {
        let data = data();
        let servers = data.store.language_servers();
        let server = ChatLanguageServer::per_chat(servers)("c1");
        let body = serde_json::json!({"path": "a.ts"});
        let asked = cx.update(|cx| server.post("hover", body, cx));
        let answer = cx.foreground_executor().block_test(asked);
        assert_eq!(answer.ok(), Some(Value::Null));
    }
}
