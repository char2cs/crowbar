const CONTENT: &str = "/v1/documents/content";

use std::sync::Arc;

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
            .ok_or(Error::NoFolder)?;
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
            .ok_or(Error::NoFolder)?;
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

fn owner_of(
    state: &State,
    chat: &str,
    file: &DocumentPath,
) -> Option<(daemonapi::Client, daemonapi::Route)> {
    let Some(client) = state.client_of_chat(chat) else {
        let (client, path) = departed_file(state, (chat, file))?;
        return Some((client, daemonapi::Route::host_document_content(&path)));
    };
    if file.is_host() {
        return Some((
            state.local_client()?,
            daemonapi::Route::host_document_content(file.as_str()),
        ));
    }
    let route = daemonapi::Route::document_content(chat, file.as_str());
    Some((client, route))
}

fn writer_of(
    state: &State,
    (chat, file): (&str, &DocumentPath),
    content: &str,
) -> Option<(daemonapi::Client, Value)> {
    let path = file.as_str();
    let Some(client) = state.client_of_chat(chat) else {
        let (client, path) = departed_file(state, (chat, file))?;
        return Some((client, json!({ "path": path, "content": content })));
    };
    if file.is_host() {
        return Some((
            state.local_client()?,
            json!({ "path": path, "content": content }),
        ));
    }
    let body = json!({ "workspaceId": chat, "path": path, "content": content });
    Some((client, body))
}

fn departed_file(
    state: &State,
    (chat, file): (&str, &DocumentPath),
) -> Option<(daemonapi::Client, String)> {
    let (client, root) = state.departed_thread(chat)?;
    if file.is_host() {
        return Some((state.local_client()?, file.as_str().to_owned()));
    }
    let path = root?.join(file.as_str()).to_str()?.to_owned();
    Some((client, path))
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc;

    use super::*;
    use crate::model::live::HostSpec;
    use crate::model::live::held::FolderRecord;
    use crate::test_support::{FakeDaemon, state, state_on};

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

    const ON_DISK: &str = "/v1/documents/content?path=/work/tree/src/a.ts";

    fn thread_left(mut held: (State, Arc<FakeDaemon>)) -> (Documents, Arc<FakeDaemon>) {
        let folder = FolderRecord {
            id: "work".into(),
            path: "/work/tree".into(),
            for_thread: "hc".into(),
            ..FolderRecord::default()
        };
        held.0.hosts[0].store.folders.put("work", u64::MAX, folder);
        held.0.hosts[0].store.forget_thread("hc");
        let hub = Hub::new(held.0, Arc::new(|| {}));
        let handle = Handle::current();
        (Documents { hub, handle }, held.1)
    }

    fn put_body(daemon: &FakeDaemon) -> Option<Value> {
        let seen = daemon.seen();
        seen.iter()
            .find(|call| call.method == "PUT")
            .and_then(|call| call.body.clone())
    }

    fn remote() -> (State, Arc<FakeDaemon>) {
        state_on(HostSpec {
            id: "box".into(),
            name: "Box".into(),
            endpoint: Some("box:3737".into()),
        })
    }

    #[tokio::test(flavor = "multi_thread")]
    async fn a_departed_thread_s_file_is_written_where_it_is_on_its_own_machine() {
        for held in [state(), remote()] {
            let (documents, daemon) = thread_left(held);
            daemon.ok("PUT", "/v1/documents/content", r#"{"version":"v2"}"#);
            let written = tokio::task::spawn_blocking(move || write(&documents, "hc").unwrap());
            assert!(written.await.unwrap());
            let body = json!({"path": "/work/tree/src/a.ts", "content": "b"});
            assert_eq!(put_body(&daemon), Some(body));
        }
    }

    #[tokio::test(flavor = "multi_thread")]
    async fn a_departed_thread_s_file_is_read_and_saved_against_its_version() {
        let (documents, daemon) = thread_left(state());
        daemon.ok("GET", ON_DISK, r#"{"content":"a","version":"v1"}"#);
        daemon.ok("PUT", "/v1/documents/content", r#"{"version":"v2"}"#);
        let answered = tokio::task::spawn_blocking(move || versioned(&documents));
        assert_eq!(answered.await.unwrap().1.as_deref(), Some("v2"));
        assert_eq!(put_body(&daemon).unwrap()["baseVersion"], "v1");
    }

    #[tokio::test(flavor = "multi_thread")]
    async fn a_thread_that_left_with_no_folder_known_is_refused_in_plain_words() {
        let (mut held, _daemon) = state();
        held.hosts[0].store.folders.retain(|_, _| false);
        held.hosts[0].store.spaces.retain(|_, _| false);
        held.hosts[0].store.forget_thread("hc");
        let hub = Hub::new(held, Arc::new(|| {}));
        let handle = Handle::current();
        let refused = write(&Documents { hub, handle }, "hc").unwrap_err();
        assert!(!refused.to_string().contains("hc"), "{refused}");
    }

    #[tokio::test(flavor = "multi_thread")]
    async fn a_thread_that_came_back_is_written_as_a_thread_again() {
        let (documents, daemon) = thread_left(state());
        documents.hub.edit(|held| {
            let back = state().0.hosts[0].store.threads.get("hc").cloned();
            let back = back.expect("the fixture's thread");
            held.hosts[0].store.threads.put("hc", u64::MAX, back);
        });
        daemon.ok("PUT", "/v1/documents/content", r#"{"version":"v2"}"#);
        let written = tokio::task::spawn_blocking(move || write(&documents, "hc").unwrap());
        assert!(written.await.unwrap());
        assert_eq!(put_body(&daemon).unwrap()["workspaceId"], "hc");
    }
}
