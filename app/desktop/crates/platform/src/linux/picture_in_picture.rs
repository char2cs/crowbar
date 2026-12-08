use raw_window_handle::RawWindowHandle;
use x11rb::connection::Connection as _;
use x11rb::cookie::Cookie;
use x11rb::errors::{ConnectError, ReplyError};
use x11rb::protocol::xproto::{
    AtomEnum, ClientMessageEvent, ConnectionExt as _, EventMask, PropMode,
};
use x11rb::rust_connection::RustConnection;
use x11rb::wrapper::ConnectionExt as _;

use crate::error::Error;
use crate::linux::float::xid;

const ADD: u32 = 1;
const FROM_APPLICATION: u32 = 1;
const FUNCTIONS: u32 = 1;
const RESIZE: u32 = 2;
const MOVE: u32 = 4;
const CLOSE: u32 = 32;
const HINTS: usize = 5;
const HINT_WORDS: u32 = 5;
const WORDS: u8 = 32;
const STATE: &str = "_NET_WM_STATE";
const KEPT: [&str; 2] = ["_NET_WM_STATE_ABOVE", "_NET_WM_STATE_STICKY"];
const MOTIF: &str = "_MOTIF_WM_HINTS";
const DESKTOP: &str = "_NET_WM_DESKTOP";
const EVERY_DESKTOP: u32 = u32::MAX;

pub fn picture_in_picture(window: RawWindowHandle) -> Result<(), Error> {
    let window = xid(window)?;
    let (connection, screen) = RustConnection::connect(None)?;
    let root = connection
        .setup()
        .roots
        .get(screen)
        .ok_or(ConnectError::InvalidScreen)?
        .root;
    keep_above(&connection, (root, window))
        .and_then(|()| on_every_desktop(&connection, (root, window)))
        .and_then(|()| move_resize_close(&connection, window))
        .map_err(Error::KeepAbove)
}

fn to_the_manager() -> EventMask {
    EventMask::SUBSTRUCTURE_REDIRECT | EventMask::SUBSTRUCTURE_NOTIFY
}

fn atom(
    connection: &RustConnection,
    name: &str,
) -> Result<u32, ReplyError> {
    Ok(connection
        .intern_atom(false, name.as_bytes())?
        .reply()?
        .atom)
}

fn keep_above(
    connection: &RustConnection,
    (root, window): (u32, u32),
) -> Result<(), ReplyError> {
    let state = atom(connection, STATE)?;
    let [above, sticky] = [atom(connection, KEPT[0])?, atom(connection, KEPT[1])?];
    let held = connection
        .get_property(false, window, state, AtomEnum::ATOM, 0, u32::MAX)?
        .reply()?;
    let mut states: Vec<u32> = held.value32().into_iter().flatten().collect();
    let missing: Vec<u32> = [above, sticky]
        .into_iter()
        .filter(|kept| !states.contains(kept))
        .collect();
    states.extend(missing);
    connection.change_property32(PropMode::REPLACE, window, state, AtomEnum::ATOM, &states)?;
    let asked = ClientMessageEvent::new(
        WORDS,
        window,
        state,
        [ADD, above, sticky, FROM_APPLICATION, 0],
    );
    connection
        .send_event(false, root, to_the_manager(), asked)?
        .check()
}

fn on_every_desktop(
    connection: &RustConnection,
    (root, window): (u32, u32),
) -> Result<(), ReplyError> {
    let desktop = atom(connection, DESKTOP)?;
    connection.change_property32(
        PropMode::REPLACE,
        window,
        desktop,
        AtomEnum::CARDINAL,
        &[EVERY_DESKTOP],
    )?;
    let asked = ClientMessageEvent::new(
        WORDS,
        window,
        desktop,
        [EVERY_DESKTOP, FROM_APPLICATION, 0, 0, 0],
    );
    connection
        .send_event(false, root, to_the_manager(), asked)?
        .check()
}

fn move_resize_close(
    connection: &RustConnection,
    window: u32,
) -> Result<(), ReplyError> {
    let motif = atom(connection, MOTIF)?;
    let held = connection
        .get_property(false, window, motif, motif, 0, HINT_WORDS)
        .map_err(ReplyError::from)
        .and_then(Cookie::reply)?;
    let hints = limited(held.value32().into_iter().flatten());
    connection
        .change_property32(PropMode::REPLACE, window, motif, motif, &hints)?
        .check()
}

fn limited(held: impl IntoIterator<Item = u32>) -> [u32; HINTS] {
    let mut hints = [0; HINTS];
    hints
        .iter_mut()
        .zip(held)
        .for_each(|(hint, value)| *hint = value);
    let [flags, _, decorations, input, status] = hints;
    [
        flags | FUNCTIONS,
        MOVE | RESIZE | CLOSE,
        decorations,
        input,
        status,
    ]
}

#[cfg(test)]
mod tests {
    use std::num::NonZeroU32;

    use raw_window_handle::XcbWindowHandle;
    use x11rb::protocol::Event;
    use x11rb::protocol::xproto::{
        ChangeWindowAttributesAux, CreateWindowAux, QueryTreeReply, WindowClass,
    };
    use x11rb::{COPY_DEPTH_FROM_PARENT, CURRENT_TIME};

    use super::*;
    use crate::linux::float::FloatPlacer;

    const FROM_A_PAGER: u32 = 2;

    #[test]
    fn only_moving_resizing_and_closing_are_left_and_the_decorations_kept() {
        let cases = [
            ("no hints yet", vec![], [1, 38, 0, 0, 0]),
            ("client decorations", vec![2, 0, 0, 0, 0], [3, 38, 0, 0, 0]),
            ("server decorations", vec![2, 0, 1, 0, 0], [3, 38, 1, 0, 0]),
            ("every function", vec![1, 1, 0, 0, 0], [1, 38, 0, 0, 0]),
        ];
        for (what, held, want) in cases {
            assert_eq!(limited(held), want, "{what}");
        }
    }

    fn raw(window: u32) -> RawWindowHandle {
        RawWindowHandle::Xcb(XcbWindowHandle::new(NonZeroU32::new(window).unwrap()))
    }

    fn window_in(
        connection: &RustConnection,
        root: u32,
        aux: &CreateWindowAux,
    ) -> u32 {
        let window = connection.generate_id().unwrap();
        connection
            .create_window(
                COPY_DEPTH_FROM_PARENT,
                window,
                root,
                0,
                0,
                200,
                150,
                0,
                WindowClass::INPUT_OUTPUT,
                0,
                aux,
            )
            .unwrap();
        connection.map_window(window).unwrap();
        connection.flush().unwrap();
        window
    }

    fn managed(
        connection: &RustConnection,
        root: u32,
    ) -> u32 {
        let aux = CreateWindowAux::new().event_mask(EventMask::STRUCTURE_NOTIFY);
        let window = window_in(connection, root, &aux);
        std::iter::repeat_with(|| connection.wait_for_event().unwrap())
            .find(|event| matches!(event, Event::ReparentNotify(framed) if framed.window == window))
            .unwrap();
        window
    }

    fn values(
        connection: &RustConnection,
        (window, name): (u32, &str),
    ) -> Vec<u32> {
        let property = atom(connection, name).unwrap();
        let held = connection
            .get_property(false, window, property, AtomEnum::ANY, 0, u32::MAX)
            .unwrap()
            .reply()
            .unwrap();
        held.value32().into_iter().flatten().collect()
    }

    fn atoms(
        connection: &RustConnection,
        names: &[&str],
    ) -> Vec<u32> {
        names
            .iter()
            .map(|name| atom(connection, name).unwrap())
            .collect()
    }

    fn activated(
        connection: &RustConnection,
        root: u32,
        window: u32,
    ) {
        let active = atom(connection, "_NET_ACTIVE_WINDOW").unwrap();
        let asked =
            ClientMessageEvent::new(WORDS, window, active, [FROM_A_PAGER, CURRENT_TIME, 0, 0, 0]);
        let mask = EventMask::SUBSTRUCTURE_REDIRECT | EventMask::SUBSTRUCTURE_NOTIFY;
        connection.send_event(false, root, mask, asked).unwrap();
        connection.flush().unwrap();
        std::iter::repeat_with(|| connection.wait_for_event().unwrap())
            .find(|event| {
                matches!(event, Event::PropertyNotify(changed) if changed.atom == active)
                    && values(connection, (root, "_NET_ACTIVE_WINDOW")) == [window]
            })
            .unwrap();
    }

    fn top_of(
        connection: &RustConnection,
        window: u32,
    ) -> u32 {
        let tree =
            |window| -> QueryTreeReply { connection.query_tree(window).unwrap().reply().unwrap() };
        let mut top = window;
        let mut above = tree(top);
        while above.parent != above.root {
            top = above.parent;
            above = tree(top);
        }
        top
    }

    fn the_manager_keeps_a_pip_window_above_on_every_desktop_with_fewer_functions(
        connection: &RustConnection,
        root: u32,
    ) -> u32 {
        let pip = managed(connection, root);
        let other = managed(connection, root);
        picture_in_picture(raw(pip)).unwrap();
        activated(connection, root, other);
        let stacking = values(connection, (root, "_NET_CLIENT_LIST_STACKING"));
        let at = |window| stacking.iter().position(|listed| *listed == window);
        assert!(
            at(pip) > at(other),
            "the pip window under another: {stacking:?}"
        );
        let state = values(connection, (pip, STATE));
        let above = atom(connection, KEPT[0]).unwrap();
        assert!(state.contains(&above), "kept above: {state:?}");
        let desktop = values(connection, (pip, DESKTOP));
        assert_eq!(desktop, [EVERY_DESKTOP], "on every desktop");
        only_moved_resized_and_closed(connection, pip);
        pip
    }

    fn only_moved_resized_and_closed(
        connection: &RustConnection,
        pip: u32,
    ) {
        let hints = values(connection, (pip, MOTIF));
        assert_eq!(
            hints.get(..2),
            Some([FUNCTIONS, MOVE | RESIZE | CLOSE].as_slice()),
            "the manager is told only move, resize and close"
        );
        let allowed = values(connection, (pip, "_NET_WM_ALLOWED_ACTIONS"));
        let wanted = atoms(
            connection,
            &[
                "_NET_WM_ACTION_MOVE",
                "_NET_WM_ACTION_RESIZE",
                "_NET_WM_ACTION_CLOSE",
            ],
        );
        assert!(
            wanted.iter().all(|action| allowed.contains(action)),
            "{allowed:?}"
        );
    }

    fn a_float_stays_above_its_pip_owner_when_the_owner_is_raised(
        connection: &RustConnection,
        root: u32,
        pip: u32,
    ) {
        let float = window_in(
            connection,
            root,
            &CreateWindowAux::new().override_redirect(1),
        );
        let placer = FloatPlacer::connect().unwrap();
        placer.cover(raw(float), raw(pip)).unwrap();
        activated(connection, root, pip);
        let stacked = connection
            .query_tree(root)
            .unwrap()
            .reply()
            .unwrap()
            .children;
        let at = |window| stacked.iter().position(|listed| *listed == window);
        let owner = top_of(connection, pip);
        assert!(
            at(float) > at(owner),
            "the raised owner covers its float: {stacked:?}"
        );
    }

    #[test]
    #[ignore = "needs display"]
    fn a_pip_window_is_kept_above_by_the_window_manager_under_its_floats() {
        let (connection, screen) = RustConnection::connect(None).unwrap();
        let root = connection.setup().roots[screen].root;
        let manager = values(&connection, (root, "_NET_SUPPORTING_WM_CHECK"));
        assert!(
            !manager.is_empty(),
            "these cases need a running window manager"
        );
        let watch = ChangeWindowAttributesAux::new().event_mask(EventMask::PROPERTY_CHANGE);
        connection.change_window_attributes(root, &watch).unwrap();
        let pip = the_manager_keeps_a_pip_window_above_on_every_desktop_with_fewer_functions(
            &connection,
            root,
        );
        a_float_stays_above_its_pip_owner_when_the_owner_is_raised(&connection, root, pip);
    }

    #[test]
    fn a_handle_that_is_not_an_x_window_is_refused() {
        let web = RawWindowHandle::Web(raw_window_handle::WebWindowHandle::new(1));
        assert!(
            matches!(picture_in_picture(web), Err(Error::ForeignWindow)),
            "refused"
        );
    }
}
