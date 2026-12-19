use gpui::{Entity, Subscription, Task};

use crate::daemon::backend::notice::connection_notice::ConnectionNotice;
use crate::daemon::backend::notice::crash_panel::CrashPanel;
use crate::shell::shell_view::compose::assembly::space::workspace::Workspace;

pub(crate) struct BackendWatch {
    pub(crate) connection: ConnectionNotice,
    pub(crate) warning: Option<Task<()>>,
    pub(crate) crash: Option<(Entity<CrashPanel>, Subscription)>,
    pub(crate) workspace: Entity<Workspace>,
}
