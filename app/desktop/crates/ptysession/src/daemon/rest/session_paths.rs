use daemonapi::IdeOwner;

use crate::error::{Error, Result};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SessionPaths(String);

impl SessionPaths {
    pub fn of(owner: &str) -> Result<Self> {
        let owner = IdeOwner::parse(owner);
        match &owner {
            IdeOwner::Thread(thread) => checked(thread)?,
            IdeOwner::Row { space, folder } => checked(space).and_then(|()| checked(folder))?,
        }
        Ok(Self(format!("{}/terminals", owner.base())))
    }

    pub fn project_home(project: &str) -> Result<Self> {
        checked(project)?;
        Ok(Self(format!("/v1/spaces/{project}/terminals")))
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
    const REFUSED_ROWS: [&str; 4] = ["row:p/1:f", "row:p:f/2", "row::f", "row:p:"];
    const OWNERS: [(&str, &str); 2] = [
        ("c-1", "/v1/threads/c-1/terminals"),
        ("row:p-1:f-2", "/v1/spaces/p-1/folders/f-2/terminals"),
    ];

    #[test]
    fn paths_follow_the_daemon_routes() {
        for (owner, path) in OWNERS {
            let base = SessionPaths::of(owner).unwrap();
            assert_eq!(base.create_path(), path);
            assert_eq!(base.stream_path("s1"), format!("{path}/s1/ws"));
            assert_eq!(base.kill_path("s1"), format!("{path}/s1"));
        }
        let home = SessionPaths::project_home("p-1").unwrap();
        assert_eq!(home.create_path(), "/v1/spaces/p-1/terminals");
    }

    #[test]
    fn an_id_cannot_change_the_path() {
        for id in REFUSED {
            assert!(SessionPaths::of(id).is_err(), "{id:?} must be refused");
            assert!(SessionPaths::project_home(id).is_err(), "{id:?}");
        }
        for key in REFUSED_ROWS {
            assert!(SessionPaths::of(key).is_err(), "{key:?} must be refused");
        }
    }
}
