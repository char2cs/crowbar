use serde_json::Value;

use crate::model::editing::decode;
use crate::model::live::DocumentBody;
use crate::model::sidebar::sidebar_commands::FileError;

pub(super) const CONTENT: &str = "/v1/documents/content";

pub(super) struct WriteCall {
    pub(super) client: daemonapi::Client,
    pub(super) route: daemonapi::Route,
    pub(super) body: Value,
    pub(super) sent: String,
}

impl WriteCall {
    pub(super) async fn send(self) -> Result<Option<String>, FileError> {
        let put = daemonapi::Call::put(CONTENT).json(self.body.clone());
        match self.client.send(put).await {
            Ok(answer) => Ok(version_of(&answer)),
            Err(lost) if lost.answer_lost() => self.found_written(lost).await,
            Err(error) => Err(FileError::Daemon(error.into())),
        }
    }

    async fn found_written(
        self,
        lost: daemonapi::Error,
    ) -> Result<Option<String>, FileError> {
        let read: Result<DocumentBody, daemonapi::Error> = self.client.read(self.route).await;
        let holds = |body: &DocumentBody| decode::text(body).is_ok_and(|text| text == self.sent);
        match read {
            Ok(body) if holds(&body) => Ok(body.version),
            _ => Err(FileError::Daemon(lost.into())),
        }
    }
}

fn version_of(answer: &Value) -> Option<String> {
    let version = answer.get("version").and_then(Value::as_str);
    version.map(str::to_owned)
}

#[cfg(test)]
mod tests {
    use protocol::DocumentPath;
    use serde_json::json;

    use super::*;
    use crate::test_support::state;

    #[tokio::main(flavor = "current_thread")]
    async fn lost_over(disk: &'static str) -> Option<String> {
        let (state, daemon) = state();
        daemon.proxied(("PUT", CONTENT), 502, protocol::ANSWER_LOST);
        let route = "/v1/documents/content?workspace=hc&path=src/a.ts";
        daemon.ok("GET", route, disk);
        let file = DocumentPath::new("src/a.ts").unwrap();
        let call = WriteCall {
            client: state.client_of_chat("hc").unwrap(),
            route: daemonapi::Route::document_content("hc", file.as_str()),
            body: json!({ "content": "b", "baseVersion": "v1" }),
            sent: "b".to_owned(),
        };
        call.send().await.ok().flatten()
    }

    #[test]
    fn a_write_whose_answer_was_lost_is_done_only_when_the_file_holds_what_was_sent() {
        let cases = [
            (r#"{"content":"b","version":"v2"}"#, Some("v2")),
            (r#"{"content":"a","version":"v1"}"#, None),
            (r#"{"content":"theirs","version":"v3"}"#, None),
            ("not an answer", None),
        ];
        for (disk, written) in cases {
            assert_eq!(lost_over(disk).as_deref(), written, "over {disk}");
        }
    }
}
