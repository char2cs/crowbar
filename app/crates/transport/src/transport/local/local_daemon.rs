use std::sync::Arc;

use crate::error::Error;
use crate::transport::local::socket_locator::SocketLocator;

pub(crate) enum LocalDaemon {
    Located(Arc<dyn SocketLocator>),
    Absent,
}

impl LocalDaemon {
    pub(crate) fn locator(&self) -> Result<&dyn SocketLocator, Error> {
        match self {
            Self::Located(locator) => Ok(locator.as_ref()),
            Self::Absent => Err(Error::NoHostNamed),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::path::PathBuf;

    use super::*;

    #[test]
    fn a_located_daemon_gives_its_socket_and_an_absent_one_is_an_error_of_its_own() {
        let socket = PathBuf::from("/tmp/crowbar.sock");
        let located = LocalDaemon::Located(Arc::new(socket.clone()));
        assert_eq!(located.locator().unwrap().socket_path(), Some(socket));
        assert!(matches!(
            LocalDaemon::Absent.locator().err(),
            Some(Error::NoHostNamed)
        ));
    }
}
