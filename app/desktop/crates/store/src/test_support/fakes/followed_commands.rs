use std::sync::Arc;

use tokio::runtime::Handle;

use crate::model::live::Fleet;
use crate::model::live::Hub;
use crate::model::live::OutcomeSink;
use crate::model::sidebar::sidebar_commands::SidebarCommands;
use crate::test_support::{FakeDaemon, FakeFiles, state};

pub(crate) fn followed_commands(
    outcome: OutcomeSink,
    files: &Arc<FakeFiles>,
) -> (SidebarCommands, Arc<FakeDaemon>) {
    let (mut state, daemon) = state();
    state
        .panels
        .follow(crate::model::live::Follower::MAIN, Some("hc".into()));
    let transport: Arc<dyn protocol::DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
    let hub = Hub::new(state, Arc::new(|| {}));
    let commands = SidebarCommands {
        fleet: Fleet::new(
            &Handle::current(),
            &hub,
            crate::test_support::quiet_wiring(&transport),
        ),
        hub,
        handle: Handle::current(),
        outcome,
        files: Arc::<FakeFiles>::clone(files),
        follower: crate::model::live::Follower::MAIN,
    };
    (commands, daemon)
}
