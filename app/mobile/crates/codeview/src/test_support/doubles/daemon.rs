use std::cell::RefCell;

use terminal::{ClientMessage, DaemonFrame};
use terminalview::Peer;

pub(crate) struct Daemon {
    peer: Peer,
    typed: RefCell<String>,
    sizes: RefCell<Vec<(u16, u16)>>,
}

impl Daemon {
    pub(crate) fn new(peer: Peer) -> Self {
        Self {
            peer,
            typed: RefCell::default(),
            sizes: RefCell::default(),
        }
    }

    pub(crate) fn typed(&self) -> String {
        self.listen();
        self.typed.take()
    }

    pub(crate) fn sizes(&self) -> Vec<(u16, u16)> {
        self.listen();
        self.sizes.take()
    }

    pub(crate) fn prints(
        &self,
        text: &str,
    ) {
        let frame = DaemonFrame::Output(text.as_bytes().to_vec());
        assert!(self.peer.deliver_blocking(frame), "the terminal listens");
    }

    fn listen(&self) {
        while let Some(message) = self.peer.try_next_message() {
            self.hear(message);
        }
    }

    fn hear(
        &self,
        message: ClientMessage,
    ) {
        match message {
            ClientMessage::Input(text) => self.typed.borrow_mut().push_str(&text),
            ClientMessage::Resize { columns, rows } => {
                self.sizes.borrow_mut().push((columns, rows));
            },
            ClientMessage::Theme { .. } => {},
        }
    }
}
