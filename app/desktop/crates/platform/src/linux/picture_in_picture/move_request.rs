use x11rb::errors::ReplyError;
use x11rb::protocol::xproto::{ClientMessageEvent, ConnectionExt as _, KeyButMask};
use x11rb::rust_connection::RustConnection;

use super::{FROM_APPLICATION, WORDS, atom, connected, to_the_manager};
use crate::error::Error;

pub(super) const MOVE_RESIZE: &str = "_NET_WM_MOVERESIZE";
pub(super) const MOVE: u32 = 8;
pub(super) const LEFT_BUTTON: u32 = 1;

pub fn move_with_pointer(window: u32) -> Result<(), Error> {
    let (connection, root) = connected()?;
    asked_to_move(&connection, (root, window)).map_err(|source| Error::Move { window, source })
}

fn asked_to_move(
    connection: &RustConnection,
    (root, window): (u32, u32),
) -> Result<(), ReplyError> {
    let pointer = connection.query_pointer(root)?.reply()?;
    if !pointer.mask.contains(KeyButMask::BUTTON1) {
        return Ok(());
    }
    let move_resize = atom(connection, MOVE_RESIZE)?;
    let at = [pointer.root_x, pointer.root_y].map(signed_word);
    let asked = ClientMessageEvent::new(
        WORDS,
        window,
        move_resize,
        [at[0], at[1], MOVE, LEFT_BUTTON, FROM_APPLICATION],
    );
    connection
        .send_event(false, root, to_the_manager(), asked)?
        .check()
}

fn signed_word(coordinate: i16) -> u32 {
    u32::from_ne_bytes(i32::from(coordinate).to_ne_bytes())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_coordinate_left_of_the_screen_is_sent_as_its_signed_word() {
        assert_eq!([-1, 0, 300].map(signed_word), [u32::MAX, 0, 300]);
    }
}
