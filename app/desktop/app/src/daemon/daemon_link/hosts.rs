use store::HostSpec;

use crate::daemon::daemon_link::{DaemonLink, LOCAL_HOST};

const LOCAL_NAME: &str = "Local";

impl DaemonLink {
    pub(crate) fn hosts(&self) -> Vec<HostSpec> {
        let local = HostSpec {
            id: LOCAL_HOST.to_owned(),
            name: LOCAL_NAME.to_owned(),
            endpoint: None,
        };
        let paired = self.desk.paired(&self.registry);
        std::iter::once(local).chain(paired).collect()
    }
}

#[cfg(test)]
mod tests {
    use crate::system::test_support::link_without_daemon;

    #[test]
    fn this_computer_is_always_the_first_host() {
        let hosts = link_without_daemon().hosts();
        let first = hosts
            .first()
            .map(|host| (host.id.as_str(), host.name.as_str()));
        assert_eq!(first, Some(("local", "Local")));
    }
}
