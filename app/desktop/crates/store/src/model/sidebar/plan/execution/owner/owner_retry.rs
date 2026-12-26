use daemonapi::{Call, Route};

use crate::extensions::{ActionTarget, HostExtensions};

pub(crate) fn call(
    extensions: &HostExtensions,
    (extension, action): (&str, &str),
    target: &ActionTarget,
) -> Option<Call> {
    let (space, folder) = target.space.as_deref().zip(target.folder.as_deref())?;
    let retries = crate::extensions::declared_retry_actions(&extensions.entries());
    retries
        .iter()
        .any(|retry| retry.extension == extension && retry.id == action)
        .then(|| {
            Call::post(Route::folder_retry(space, folder))
                .idempotent(&daemonapi::Uuid::random().to_string())
        })
}

#[cfg(test)]
mod tests {
    use super::*;

    const CONTRIBUTIONS: &str = concat!(
        r#"{"extensions":[{"id":"git","actions":["#,
        r#"{"id":"git.retry","surface":"row","placement":"hover","on":"stated","retry":true},"#,
        r#"{"id":"git.plain","surface":"row","placement":"hover","on":"stated"}]}]}"#,
    );
    const RECORDS: &str = concat!(
        r#"{"extensions":[{"id":"git","desired":"enabled","state":"running","version":"1"}],"#,
        r#""safeMode":{"active":false,"blamed":[]}}"#,
    );

    fn assert_routes(
        extensions: &HostExtensions,
        (folder, loose): (&ActionTarget, &ActionTarget),
    ) {
        let cases = [
            (
                ("git", "git.retry"),
                folder,
                Some("/v1/spaces/p/folders/f/retry"),
            ),
            (("git", "git.plain"), folder, None),
            (("dw", "git.retry"), folder, None),
            (("git", "git.retry"), loose, None),
        ];
        for (named, target, path) in cases {
            let sent = call(extensions, named, target).map(|call| call.path);
            assert_eq!(sent.as_deref(), path, "{named:?}");
        }
    }

    #[tokio::test]
    async fn only_a_declared_retry_action_on_a_folder_takes_the_retry_route() {
        let extensions = crate::test_support::connected(CONTRIBUTIONS, RECORDS).await;
        let folder = ActionTarget {
            space: Some("p".into()),
            folder: Some("f".into()),
            thread: None,
        };
        let loose = ActionTarget {
            folder: None,
            ..folder.clone()
        };
        assert_routes(&extensions, (&folder, &loose));
    }
}
