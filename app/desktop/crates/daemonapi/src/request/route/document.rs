use crate::request::route::IdeOwner;
use crate::request::route::query::encode;

pub(crate) fn content(
    owner: &IdeOwner,
    path: &str,
) -> String {
    let (kind, id) = match owner {
        IdeOwner::Thread(thread) => ("workspace", thread),
        IdeOwner::Row { folder, .. } => ("folder", folder),
    };
    format!(
        "/v1/documents/content?{kind}={}&path={}",
        encode(id),
        encode(path)
    )
}

pub(crate) fn host_content(path: &str) -> String {
    format!("/v1/documents/content?path={}", encode(path))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_workspace_and_path_are_encoded() {
        assert_eq!(
            content(&IdeOwner::parse("w 1"), "a/b.txt"),
            "/v1/documents/content?workspace=w%201&path=a/b.txt"
        );
        assert_eq!(
            host_content("/etc/my hosts"),
            "/v1/documents/content?path=/etc/my%20hosts"
        );
    }
}
