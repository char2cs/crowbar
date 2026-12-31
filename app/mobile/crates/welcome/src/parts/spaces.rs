use gpui::App;
use protocol::HostId;

use crate::parts::space::Space;

pub trait Spaces {
    fn arrived_from(
        &self,
        host: &HostId,
        cx: &App,
    ) -> Option<Vec<Space>>;
}
