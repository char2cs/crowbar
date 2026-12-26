use crate::daemon::daemon_link::DaemonLink;
use crate::system::test_support::options_without_a_daemon;

pub(crate) fn link_without_daemon() -> DaemonLink {
    let unheard = |_: &tokio::runtime::Handle| Ok(async_channel::bounded(1).1);
    DaemonLink::start(&options_without_a_daemon(), unheard).unwrap()
}
