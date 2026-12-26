use std::net::TcpListener;

pub(crate) struct SocketWatch(TcpListener);

impl SocketWatch {
    pub(crate) fn listening() -> std::io::Result<Self> {
        let listener = TcpListener::bind("127.0.0.1:0")?;
        listener.set_nonblocking(true)?;
        Ok(Self(listener))
    }

    pub(crate) fn port(&self) -> std::io::Result<u16> {
        Ok(self.0.local_addr()?.port())
    }

    pub(crate) fn was_never_dialled(&self) -> bool {
        self.0
            .accept()
            .is_err_and(|error| error.kind() == std::io::ErrorKind::WouldBlock)
    }
}
