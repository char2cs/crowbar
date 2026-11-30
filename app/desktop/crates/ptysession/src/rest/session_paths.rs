use crate::error::{Error, Result};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SessionPaths(String);

impl SessionPaths {
    pub fn chat(chat: &str) -> Result<Self> {
        checked(chat)?;
        Ok(Self(format!("/v0/chats/{chat}/terminals")))
    }

    pub fn project_home(project: &str) -> Result<Self> {
        checked(project)?;
        Ok(Self(format!("/v0/projects/{project}/home/terminals")))
    }

    #[must_use]
    pub fn create_path(&self) -> &str {
        &self.0
    }

    pub(crate) fn kill_path(
        &self,
        session: &str,
    ) -> String {
        format!("{}/{session}", self.0)
    }

    pub(crate) fn stream_path(
        &self,
        session: &str,
    ) -> String {
        format!("{}/{session}/ws", self.0)
    }
}

fn checked(id: &str) -> Result<()> {
    let plain = |c: char| c.is_ascii_alphanumeric() || c == '-' || c == '_';
    if id.is_empty() || !id.chars().all(plain) {
        return Err(Error::ChatId(id.to_owned()));
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    const REFUSED: [&str; 4] = ["", "a/b", "a?b", "a b"];

    #[test]
    fn paths_follow_the_daemon_routes() {
        let base = SessionPaths::chat("c-1").unwrap();
        assert_eq!(base.create_path(), "/v0/chats/c-1/terminals");
        assert_eq!(base.stream_path("s1"), "/v0/chats/c-1/terminals/s1/ws");
        assert_eq!(base.kill_path("s1"), "/v0/chats/c-1/terminals/s1");
        let home = SessionPaths::project_home("p-1").unwrap();
        assert_eq!(home.create_path(), "/v0/projects/p-1/home/terminals");
    }

    #[test]
    fn an_id_cannot_change_the_path() {
        for id in REFUSED {
            assert!(SessionPaths::chat(id).is_err(), "{id:?} must be refused");
            assert!(SessionPaths::project_home(id).is_err(), "{id:?}");
        }
    }
}
