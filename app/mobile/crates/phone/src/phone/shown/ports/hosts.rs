use std::sync::Arc;

use gradient::SpaceTheme;
use keymap::Keymap;
use protocol::HostId;
use settings::LookChoice;
use tokio::runtime::Handle;
use transport::Transport;

use crate::phone::link::error::Result;

pub trait Hosts {
    fn theme(
        &self,
        space: Option<&str>,
    ) -> SpaceTheme;

    fn read(
        &self,
        thread: Option<&str>,
    );

    fn look(&self) -> LookChoice;

    fn keymap(&self) -> Keymap;

    fn line(&self) -> (Arc<Transport>, Handle);

    fn adopt(
        &self,
        host: &HostId,
        client: &str,
    ) -> Result<()>;

    fn leave(&self);

    fn come_back(&self);

    fn deliver_settings(&self);
}
