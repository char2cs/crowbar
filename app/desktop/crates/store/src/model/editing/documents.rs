const CONTENT: &str = "/v1/documents/content";

use std::sync::Arc;

use daemonapi::IdeOwner;
use protocol::DocumentPath;
use serde_json::{Value, json};
use tokio::runtime::Handle;

use crate::Store;
use crate::error::Error;
use crate::model::editing::decode;
use crate::model::editing::document_text::DocumentText;
use crate::model::editing::not_utf8::NotUtf8;
use crate::model::live::DocumentBody;
use crate::model::live::Hub;
use crate::model::live::State;
use crate::model::sidebar::sidebar_commands::{FileDone, FileError};

#[derive(Clone)]
pub struct Documents {
    hub: Arc<Hub>,
    handle: Handle,
}

impl std::fmt::Debug for Documents {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter.debug_struct("Documents").finish_non_exhaustive()
    }
}

impl Documents {
    pub fn read(
        &self,
        chat: &str,
        file: &DocumentPath,
        done: FileDone<DocumentText>,
    ) -> Result<(), Error> {
        let (client, route) = self
            .hub
            .read(|state| owner_of(state, chat, file))
            .ok_or_else(|| self.hub.read(unheld))?;
        let file = file.as_str().to_owned();
        self.handle.spawn(async move {
            let body: Result<DocumentBody, FileError> = client
                .read(route)
                .await
                .map_err(|error| FileError::Daemon(error.into()));
            done(body.and_then(|body| editable(&file, &body)));
        });
        Ok(())
    }
}

impl Documents {
    #[must_use]
    pub fn text_of_non_utf8(error: &FileError) -> Option<&str> {
        let FileError::Local { source, .. } = error else {
            return None;
        };
        let unread = source.get_ref()?.downcast_ref::<NotUtf8>()?;
        Some(&unread.shown)
    }

    pub fn write(
        &self,
        target: (&str, &DocumentPath),
        (text, base): (&str, Option<&str>),
        done: FileDone<Option<String>>,
    ) -> Result<(), Error> {
        let (chat, file) = target;
        let (client, mut body) = self
            .hub
            .read(|state| writer_of(state, (chat, file), text))
            .ok_or_else(|| self.hub.read(unheld))?;
        based_on(&mut body, base);
        self.handle.spawn(async move {
            let written = client.send(daemonapi::Call::put(CONTENT).json(body)).await;
            done(
                written
                    .map(|answer| version_of(&answer))
                    .map_err(|error| FileError::Daemon(error.into())),
            );
        });
        Ok(())
    }
}

impl Store {
    pub fn documents(&self) -> Documents {
        Documents {
            hub: Arc::clone(&self.hub),
            handle: self.commands.handle.clone(),
        }
    }
}

fn editable(
    file: &str,
    body: &DocumentBody,
) -> Result<DocumentText, FileError> {
    let text = decode::text(body).map_err(|unread| unreadable(file, unread))?;
    let version = body.version.clone();
    Ok(DocumentText { text, version })
}

fn based_on(
    body: &mut Value,
    base: Option<&str>,
) {
    if let Some(base) = base {
        body["baseVersion"] = Value::from(base);
    }
}

fn version_of(answer: &Value) -> Option<String> {
    answer["version"].as_str().map(str::to_owned)
}

fn unreadable(
    file: &str,
    unread: NotUtf8,
) -> FileError {
    FileError::Local {
        path: file.into(),
        source: std::io::Error::new(std::io::ErrorKind::InvalidData, unread),
    }
}

fn unheld(state: &State) -> Error {
    let heard_all = state.hosts.iter().all(|slot| slot.store.synced());
    if heard_all {
        return Error::ThreadGone;
    }
    Error::ThreadNotLoaded
}

fn owner_of(
    state: &State,
    chat: &str,
    file: &DocumentPath,
) -> Option<(daemonapi::Client, daemonapi::Route)> {
    if file.is_host() {
        let client = state.client_of_chat(chat).and(state.local_client())?;
        return Some((
            client,
            daemonapi::Route::host_document_content(file.as_str()),
        ));
    }
    let client = state.client_of_chat(chat)?;
    let route = daemonapi::Route::document_content(chat, file.as_str());
    Some((client, route))
}

fn writer_of(
    state: &State,
    (chat, file): (&str, &DocumentPath),
    content: &str,
) -> Option<(daemonapi::Client, Value)> {
    let path = file.as_str();
    if file.is_host() {
        let client = state.client_of_chat(chat).and(state.local_client())?;
        return Some((client, json!({ "path": path, "content": content })));
    }
    let client = state.client_of_chat(chat)?;
    let (kind, id) = match IdeOwner::parse(chat) {
        IdeOwner::Thread(thread) => ("workspaceId", thread),
        IdeOwner::Row { folder, .. } => ("folder", folder),
    };
    let body = json!({ (kind): id, "path": path, "content": content });
    Some((client, body))
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc;

    use super::*;
    use crate::model::live::Entities;
    use crate::test_support::{FakeDaemon, seed_row, state};

    fn documents() -> (Documents, Arc<FakeDaemon>) {
        let (state, daemon) = state();
        let hub = Hub::new(state, Arc::new(|| {}));
        let runtime = Handle::current();
        (
            Documents {
                hub,
                handle: runtime,
            },
            daemon,
        )
    }

    fn read(
        documents: &Documents,
        (chat, path): (&str, &str),
    ) -> Result<Result<String, String>, Error> {
        let (sender, receiver) = mpsc::channel();
        let done: FileDone<DocumentText> = Box::new(move |result| {
            sender
                .send(
                    result
                        .map(|read| read.text)
                        .map_err(|error| error.to_string()),
                )
                .unwrap();
        });
        documents.read(chat, &DocumentPath::new(path).unwrap(), done)?;
        Ok(receiver.recv().unwrap())
    }

    #[tokio::test(flavor = "multi_thread")]
    async fn a_thread_file_is_read_from_its_daemon() {
        let (documents, daemon) = documents();
        daemon.ok(
            "GET",
            "/v1/documents/content?workspace=hc&path=src/a.ts",
            r#"{"content":"let a = 1"}"#,
        );
        let text = tokio::task::spawn_blocking(move || read(&documents, ("hc", "src/a.ts")));
        assert_eq!(text.await.unwrap().unwrap(), Ok("let a = 1".to_owned()));
    }

    fn write(
        documents: &Documents,
        chat: &str,
    ) -> Result<bool, Error> {
        let (sender, receiver) = mpsc::channel();
        let done = Box::new(move |result: Result<Option<String>, FileError>| {
            sender.send(result.is_ok()).unwrap();
        });
        let file = DocumentPath::new("src/a.ts").unwrap();
        documents.write((chat, &file), ("b", None), done)?;
        Ok(receiver.recv().unwrap())
    }

    fn refused_then_written(documents: &Documents) -> (bool, bool) {
        let refused =
            write(documents, "nobody").is_err() && read(documents, ("nobody", "a.ts")).is_err();
        (refused, write(documents, "hc").unwrap())
    }

    #[tokio::test(flavor = "multi_thread")]
    async fn a_save_puts_the_whole_text_and_a_chat_not_loaded_is_refused_first() {
        let (documents, daemon) = documents();
        daemon.ok("PUT", "/v1/documents/content", r#"{"path":"src/a.ts"}"#);
        let written = tokio::task::spawn_blocking(move || refused_then_written(&documents));
        assert_eq!(
            written.await.unwrap(),
            (true, true),
            "refused, then written"
        );
        let seen = daemon.seen();
        let put = seen.iter().find(|call| call.method == "PUT").unwrap();
        let body = serde_json::json!({"workspaceId": "hc", "path": "src/a.ts", "content": "b"});
        assert_eq!(put.body, Some(body));
    }

    fn read_then_write(
        documents: &Documents,
        owner: &str,
    ) -> (Result<String, String>, bool) {
        let text = read(documents, (owner, "src/a.ts")).unwrap();
        (text, write(documents, owner).unwrap())
    }

    #[tokio::test(flavor = "multi_thread")]
    async fn a_row_s_file_is_read_and_written_under_the_row() {
        let (documents, daemon) = documents();
        documents.hub.edit(|state| seed_row(state, ("r", "")));
        daemon.ok(
            "GET",
            "/v1/documents/content?folder=r&path=src/a.ts",
            r#"{"content":"a"}"#,
        );
        daemon.ok("PUT", "/v1/documents/content", r#"{"path":"src/a.ts"}"#);
        let done = tokio::task::spawn_blocking(move || read_then_write(&documents, "row:p:r"));
        assert_eq!(done.await.unwrap(), (Ok("a".to_owned()), true));
        let seen = daemon.seen();
        let put = seen.iter().find(|call| call.method == "PUT").unwrap();
        let body = serde_json::json!({"folder": "r", "path": "src/a.ts", "content": "b"});
        assert_eq!(put.body, Some(body));
    }

    fn versioned(documents: &Documents) -> (Option<String>, Option<String>) {
        let file = DocumentPath::new("src/a.ts").unwrap();
        let (sender, receiver) = mpsc::channel();
        let read = sender.clone();
        let done: FileDone<DocumentText> =
            Box::new(move |result| read.send(result.unwrap().version).unwrap());
        documents.read("hc", &file, done).unwrap();
        let read = receiver.recv().unwrap();
        let done: FileDone<Option<String>> =
            Box::new(move |result| sender.send(result.unwrap()).unwrap());
        documents
            .write(("hc", &file), ("b", read.as_deref()), done)
            .unwrap();
        (read, receiver.recv().unwrap())
    }

    #[tokio::test(flavor = "multi_thread")]
    async fn a_save_names_the_version_it_was_read_at_and_answers_the_new_one() {
        let (documents, daemon) = documents();
        let route = "/v1/documents/content?workspace=hc&path=src/a.ts";
        daemon.ok("GET", route, r#"{"content":"a","version":"v1"}"#);
        daemon.ok("PUT", "/v1/documents/content", r#"{"version":"v2"}"#);
        let answered = tokio::task::spawn_blocking(move || versioned(&documents));
        let (read, written) = answered.await.unwrap();
        assert_eq!(
            (read.as_deref(), written.as_deref()),
            (Some("v1"), Some("v2"))
        );
        let seen = daemon.seen();
        let put = seen.iter().find(|call| call.method == "PUT").unwrap();
        assert_eq!(put.body.as_ref().unwrap()["baseVersion"], "v1");
    }

    fn forget_all(state: &mut State) {
        for slot in &mut state.hosts {
            slot.store = Entities::default();
        }
    }

    #[tokio::test(flavor = "multi_thread")]
    async fn a_thread_no_host_holds_is_gone_only_once_every_host_was_heard() {
        let (documents, _daemon) = documents();
        let said = |documents: &Documents| write(documents, "nobody").unwrap_err().to_string();
        let heard = said(&documents);
        documents.hub.edit(forget_all);
        assert_eq!(heard, Error::ThreadGone.to_string());
        assert_eq!(said(&documents), Error::ThreadNotLoaded.to_string());
    }

    #[tokio::test(flavor = "multi_thread")]
    async fn a_file_that_is_not_utf_8_is_never_read_as_editable_text() {
        let (documents, daemon) = documents();
        daemon.ok(
            "GET",
            "/v1/documents/content?workspace=hc&path=latin.txt",
            r#"{"content":"Y2Fm6Qo=","encoding":"base64"}"#,
        );
        let text = tokio::task::spawn_blocking(move || read(&documents, ("hc", "latin.txt")));
        assert!(text.await.unwrap().unwrap().is_err());
    }

    #[test]
    fn only_a_file_that_is_not_utf_8_has_bytes_to_show() {
        let unread = NotUtf8 {
            shown: "caf\u{e9}".into(),
        };
        let cases = [
            (unreadable("latin.txt", unread), Some("caf\u{e9}")),
            (FileError::NoFileName("a".into()), None),
        ];
        for (error, expected) in cases {
            assert_eq!(Documents::text_of_non_utf8(&error), expected);
        }
    }
}
