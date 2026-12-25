use protocol::DocumentPath;
use serde_json::{Value, json};

use crate::model::live::DocumentBody;
use crate::model::live::State;
use crate::model::sidebar::sidebar_commands::FileError;

const CONTENT: &str = "/v1/documents/content";

impl State {
    fn departed_thread(
        &self,
        chat: &str,
    ) -> Option<(daemonapi::Client, Option<&std::path::Path>)> {
        self.hosts.iter().find_map(|slot| {
            let root = slot.store.departed_root(chat)?;
            Some((slot.client.clone(), root.as_deref()))
        })
    }
}

pub(crate) fn host_body(
    path: &str,
    content: &str,
) -> Value {
    json!({ "path": path, "content": content })
}

pub(crate) async fn put(
    client: daemonapi::Client,
    mut body: Value,
    standing: Option<daemonapi::Route>,
) -> Result<Option<String>, FileError> {
    if let Some(route) = standing.filter(|_| body.get("baseVersion").is_none()) {
        let there: DocumentBody = client
            .read(route)
            .await
            .map_err(|error| FileError::Daemon(error.into()))?;
        based_on(&mut body, there.version.as_deref());
    }
    let written = client.send(daemonapi::Call::put(CONTENT).json(body)).await;
    written
        .map(|answer| version_of(&answer))
        .map_err(|error| FileError::Daemon(error.into()))
}

pub(crate) fn standing_file(
    state: &State,
    (chat, file): (&str, &DocumentPath),
) -> Option<daemonapi::Route> {
    if state.client_of_chat(chat).is_some() {
        return None;
    }
    let (_, path) = departed_file(state, (chat, file))?;
    Some(daemonapi::Route::host_document_content(&path))
}

pub(crate) fn based_on(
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

pub(crate) fn departed_file(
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
    use super::*;

    #[test]
    fn a_save_without_a_version_names_none() {
        let mut body = host_body("/a", "b");
        based_on(&mut body, None);
        assert_eq!(body, json!({"path": "/a", "content": "b"}));
    }
}
