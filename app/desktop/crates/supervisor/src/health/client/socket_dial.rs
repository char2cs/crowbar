use std::path::{Path, PathBuf};

use tokio::net::UnixStream;

use crate::fault::error::Error;
use crate::health::client::dial::Dial;
use crate::health::client::get::get;

pub(crate) struct SocketDial {
    path: PathBuf,
}

impl SocketDial {
    pub(crate) fn new(path: impl Into<PathBuf>) -> Self {
        Self { path: path.into() }
    }
}

impl Dial for SocketDial {
    type Stream = UnixStream;

    async fn dial(&self) -> std::io::Result<UnixStream> {
        UnixStream::connect(&self.path).await
    }
}

pub async fn fetch(
    socket: &Path,
    target: &str,
    limit: usize,
) -> Result<Vec<u8>, Error> {
    get(&SocketDial::new(socket), target, limit).await
}

#[cfg(test)]
mod tests {
    use std::io::ErrorKind;

    use super::*;

    #[tokio::test]
    async fn a_missing_socket_is_a_dial_error_with_the_os_error() {
        let error = fetch(Path::new("/nonexistent/absent.sock"), "/v1/health", 16)
            .await
            .unwrap_err();
        assert!(
            matches!(&error, Error::Dial { source } if source.kind() == ErrorKind::NotFound),
            "{error:?}"
        );
    }
}
