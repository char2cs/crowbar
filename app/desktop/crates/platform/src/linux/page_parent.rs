use x11rb::cookie::{Cookie, VoidCookie};
use x11rb::errors::ReplyError;
use x11rb::protocol::xproto::ConnectionExt as _;
use x11rb::rust_connection::RustConnection;

use crate::error::Error;

#[derive(Debug)]
pub struct PageParent {
    connection: RustConnection,
}

impl PageParent {
    pub fn connect() -> Result<Self, Error> {
        let (connection, _screen) = RustConnection::connect(None)?;
        Ok(Self { connection })
    }

    pub fn move_to(
        &self,
        window: u32,
        parent: u32,
    ) -> Result<(), Error> {
        let moved = self
            .connection
            .get_geometry(window)
            .map_err(ReplyError::from)
            .and_then(Cookie::reply)
            .and_then(|at| {
                self.connection
                    .reparent_window(window, parent, at.x, at.y)
                    .map_err(ReplyError::from)
            })
            .and_then(VoidCookie::check);
        moved.map_err(|source| Error::Reparent {
            window,
            parent,
            source,
        })
    }
}

#[cfg(test)]
mod tests {
    use x11rb::COPY_DEPTH_FROM_PARENT;
    use x11rb::connection::Connection as _;
    use x11rb::protocol::xproto::{CreateWindowAux, WindowClass};

    use super::*;

    fn window_in(
        connection: &RustConnection,
        parent: u32,
        (x, y): (i16, i16),
    ) -> u32 {
        let window = connection.generate_id().unwrap();
        connection
            .create_window(
                COPY_DEPTH_FROM_PARENT,
                window,
                parent,
                x,
                y,
                40,
                30,
                0,
                WindowClass::INPUT_OUTPUT,
                0,
                &CreateWindowAux::new().override_redirect(1),
            )
            .unwrap();
        connection.map_window(window).unwrap();
        window
    }

    #[test]
    #[ignore = "needs display"]
    fn a_page_window_moves_into_another_window_where_it_was_and_outlives_the_old_one() {
        let (connection, screen) = RustConnection::connect(None).unwrap();
        let root = connection.setup().roots[screen].root;
        let old = window_in(&connection, root, (0, 0));
        let new = window_in(&connection, root, (100, 100));
        let page = window_in(&connection, old, (7, 9));
        connection.flush().unwrap();
        PageParent::connect().unwrap().move_to(page, new).unwrap();
        connection.destroy_window(old).unwrap().check().unwrap();
        let tree = connection.query_tree(page).unwrap().reply().unwrap();
        let at = connection.get_geometry(page).unwrap().reply().unwrap();
        let shown = connection
            .get_window_attributes(page)
            .unwrap()
            .reply()
            .unwrap();
        assert_eq!(tree.parent, new, "held by the new window");
        assert_eq!((at.x, at.y), (7, 9), "where it was");
        assert_eq!(
            shown.map_state,
            x11rb::protocol::xproto::MapState::VIEWABLE,
            "shown again"
        );
    }

    #[test]
    #[ignore = "needs display"]
    fn a_window_that_is_gone_cannot_be_moved() {
        let parent = PageParent::connect().unwrap();
        let refused = parent.move_to(0x7fff_fff0, 1);
        assert!(
            matches!(
                refused,
                Err(Error::Reparent {
                    window: 0x7fff_fff0,
                    ..
                })
            ),
            "{refused:?}"
        );
    }
}
