use daemonapi::Call;

use crate::error::Result;
use crate::store::settings_core::agents::descriptor::descriptor_report::DescriptorReport;

pub(crate) const PATH: &str = "/v1/providers/descriptors";

pub(crate) async fn list(client: &daemonapi::Client) -> Result<Vec<DescriptorReport>> {
    Ok(client.read(PATH).await?)
}

pub(crate) async fn upload(
    client: &daemonapi::Client,
    text: Vec<u8>,
) -> Result<DescriptorReport> {
    Ok(client.fetch(Call::post(PATH).yaml(text)).await?)
}

pub(crate) async fn remove(
    client: &daemonapi::Client,
    id: &str,
) -> Result<()> {
    match client.send(Call::delete(format!("{PATH}/{id}"))).await {
        Ok(_) | Err(daemonapi::Error::Body { .. }) => Ok(()),
        Err(error) => Err(error.into()),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    #[tokio::test]
    async fn descriptors_are_listed_and_an_upload_posts_the_yaml_as_the_body() {
        let (state, daemon) = state();
        let client = state.hosts[0].client.clone();
        daemon.ok("GET", PATH, r#"[{"id":"claude"}]"#);
        daemon.ok("POST", PATH, r#"{"id":"mine","findings":[]}"#);
        assert_eq!(list(&client).await.unwrap().len(), 1);
        let report = upload(&client, b"id: mine\n".to_vec()).await.unwrap();
        assert_eq!(report.id, "mine");
        let seen = daemon.seen();
        let posted = seen.iter().find(|call| call.method == "POST").unwrap();
        assert!(
            posted
                .headers
                .iter()
                .any(|(name, value)| name == "content-type" && value == "application/yaml")
        );
    }

    async fn removed(
        status: u16,
        body: &str,
    ) -> std::result::Result<(), String> {
        let (state, daemon) = state();
        daemon.answer(("DELETE", "/v1/providers/descriptors/mine"), status, body);
        let client = state.hosts[0].client.clone();
        remove(&client, "mine")
            .await
            .map_err(|error| error.reason())
    }

    #[tokio::test]
    async fn a_removal_is_done_by_any_success_and_refused_in_the_daemon_s_words() {
        assert_eq!(removed(204, "").await, Ok(()));
        assert_eq!(removed(200, r#"{"success":true}"#).await, Ok(()));
        assert_eq!(removed(202, "removed").await, Ok(()));
        let shipped = r#"{"success":false,"error":"this agent ships with Crowbar"}"#;
        let refused = Err("this agent ships with Crowbar".to_owned());
        assert_eq!(removed(409, shipped).await, refused);
    }

    #[tokio::test]
    async fn a_null_answer_lists_no_descriptors() {
        let (state, daemon) = state();
        let client = state.hosts[0].client.clone();
        daemon.ok("GET", PATH, "null");
        assert_eq!(list(&client).await.unwrap().len(), 0);
    }
}
