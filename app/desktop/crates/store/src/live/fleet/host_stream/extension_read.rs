use protocol::HostId;

use crate::extensions::HostExtensionSet;
use crate::live::state::Hub;

pub(super) async fn read(
    hub: &Hub,
    extensions: &HostExtensionSet,
    host: &str,
) {
    let Ok(id) = HostId::new(host) else {
        return;
    };
    match extensions.connect(&id).await {
        Ok(()) => hub.edit_view(|_| {}),
        Err(error) => tracing::warn!(host, %error, "the host's extensions could not be read"),
    }
}
