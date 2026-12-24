use raw_window_handle::RawWindowHandle;
use x11rb::connection::Connection as _;
use x11rb::errors::{ConnectError, ReplyError};
use x11rb::protocol::xproto::{
    AtomEnum, ClientMessageEvent, ConnectionExt as _, EventMask, KeyButMask, PropMode,
};
use x11rb::rust_connection::RustConnection;
use x11rb::wrapper::ConnectionExt as _;

use crate::error::Error;
use crate::linux::x11::float::xid;

const ADD: u32 = 1;
const FROM_APPLICATION: u32 = 1;
const WORDS: u8 = 32;
const STATE: &str = "_NET_WM_STATE";
const KEPT: [&str; 2] = ["_NET_WM_STATE_ABOVE", "_NET_WM_STATE_STICKY"];
const DESKTOP: &str = "_NET_WM_DESKTOP";
const EVERY_DESKTOP: u32 = u32::MAX;
const MOVE_RESIZE: &str = "_NET_WM_MOVERESIZE";
const MOVE: u32 = 8;
const LEFT_BUTTON: u32 = 1;
const WORK_AREA: &str = "_NET_WORKAREA";
const CURRENT_DESKTOP: &str = "_NET_CURRENT_DESKTOP";
const FRAME_EXTENTS: &str = "_NET_FRAME_EXTENTS";
const MOVE_RESIZE_WINDOW: &str = "_NET_MOVERESIZE_WINDOW";
const RECT: usize = 4;
const NORTH_WEST: u32 = 1;
const X_AND_Y: u32 = 0b11 << 8;
const SOURCE_AT: u32 = 12;
type Rect = [u32; RECT];

pub fn picture_in_picture(window: RawWindowHandle) -> Result<(), Error> {
    let window = xid(window)?;
    let (connection, root) = connected()?;
    keep_above(&connection, (root, window))
        .and_then(|()| on_every_desktop(&connection, (root, window)))
        .and_then(|()| centre_in_work_area(&connection, (root, window)))
        .map_err(Error::KeepAbove)
}

pub fn move_with_pointer(window: u32) -> Result<(), Error> {
    let (connection, root) = connected()?;
    asked_to_move(&connection, (root, window)).map_err(|source| Error::Move { window, source })
}

fn connected() -> Result<(RustConnection, u32), Error> {
    let (connection, screen) = RustConnection::connect(None)?;
    let root = connection
        .setup()
        .roots
        .get(screen)
        .ok_or(ConnectError::InvalidScreen)?
        .root;
    Ok((connection, root))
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

fn centre_in_work_area(
    connection: &RustConnection,
    (root, window): (u32, u32),
) -> Result<(), ReplyError> {
    let desktop = values(connection, (root, CURRENT_DESKTOP))?
        .first()
        .copied()
        .unwrap_or_default();
    let areas = values(connection, (root, WORK_AREA))?;
    let from = usize::try_from(desktop).unwrap_or_default() * RECT;
    let area = areas.get(from..from + RECT).map(Rect::try_from);
    let Some(Ok([left, top, room_wide, room_high])) = area else {
        return Ok(());
    };
    let extents = values(connection, (window, FRAME_EXTENTS))?;
    let [near, far, above, below] = Rect::try_from(extents).unwrap_or_default();
    let size = connection.get_geometry(window)?.reply()?;
    let wide = u32::from(size.width) + near + far;
    let high = u32::from(size.height) + above + below;
    let move_resize = atom(connection, MOVE_RESIZE_WINDOW)?;
    let flags = NORTH_WEST | X_AND_Y | (FROM_APPLICATION << SOURCE_AT);
    let at = [
        left + room_wide.saturating_sub(wide) / 2,
        top + room_high.saturating_sub(high) / 2,
    ];
    let asked = ClientMessageEvent::new(WORDS, window, move_resize, [flags, at[0], at[1], 0, 0]);
    connection
        .send_event(false, root, to_the_manager(), asked)?
        .check()
}

fn values(
    connection: &RustConnection,
    (window, name): (u32, &str),
) -> Result<Vec<u32>, ReplyError> {
    let property = atom(connection, name)?;
    let held = connection
        .get_property(false, window, property, AtomEnum::ANY, 0, u32::MAX)?
        .reply()?;
    Ok(held.value32().into_iter().flatten().collect())
}

#[cfg(test)]
mod tests {
    use std::num::NonZeroU32;

    use raw_window_handle::XcbWindowHandle;
    use x11rb::protocol::Event;
    use x11rb::protocol::xproto::{
        BUTTON_PRESS_EVENT, BUTTON_RELEASE_EVENT, ChangeWindowAttributesAux, CreateWindowAux,
        QueryTreeReply, WindowClass,
    };
    use x11rb::protocol::xtest::ConnectionExt as _;
    use x11rb::{COPY_DEPTH_FROM_PARENT, CURRENT_TIME, NONE};

    use super::*;
    use crate::linux::x11::float::FloatPlacer;

    const FROM_A_PAGER: u32 = 2;
    const PANEL: u32 = 300;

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

    fn held(
        connection: &RustConnection,
        at: (u32, &str),
    ) -> Vec<u32> {
        values(connection, at).unwrap()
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
                    && held(connection, (root, "_NET_ACTIVE_WINDOW")) == [window]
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

    fn the_manager_keeps_a_pip_window_above_on_every_desktop(
        connection: &RustConnection,
        root: u32,
    ) -> u32 {
        let pip = managed(connection, root);
        let other = managed(connection, root);
        picture_in_picture(raw(pip)).unwrap();
        activated(connection, root, other);
        let stacking = held(connection, (root, "_NET_CLIENT_LIST_STACKING"));
        let at = |window| stacking.iter().position(|listed| *listed == window);
        assert!(
            at(pip) > at(other),
            "the pip window under another: {stacking:?}"
        );
        let state = held(connection, (pip, STATE));
        let above = atom(connection, KEPT[0]).unwrap();
        assert!(state.contains(&above), "kept above: {state:?}");
        let desktop = held(connection, (pip, DESKTOP));
        assert_eq!(desktop, [EVERY_DESKTOP], "on every desktop");
        pip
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

    fn pointer_at(
        connection: &RustConnection,
        root: u32,
        (x, y): (i16, i16),
    ) {
        connection
            .warp_pointer(NONE, root, 0, 0, 0, 0, x, y)
            .unwrap();
        connection.sync().unwrap();
    }

    fn button_is(
        connection: &RustConnection,
        root: u32,
        kind: u8,
    ) {
        connection
            .xtest_fake_input(
                kind,
                u8::try_from(LEFT_BUTTON).unwrap(),
                CURRENT_TIME,
                root,
                0,
                0,
                0,
            )
            .unwrap();
        connection.sync().unwrap();
    }

    fn next_move_request(
        connection: &RustConnection,
        asked: u32,
    ) -> ClientMessageEvent {
        std::iter::repeat_with(|| connection.wait_for_event().unwrap())
            .find_map(|event| match event {
                Event::ClientMessage(message) if message.type_ == asked => Some(message),
                _ => None,
            })
            .unwrap()
    }

    fn a_pip_window_opens_in_the_middle_of_the_work_area_the_panels_leave_free(
        connection: &RustConnection,
        root: u32,
    ) {
        panel_taking_the_top(connection, root);
        let area = work_area_below_the_panel(connection, root);
        let pip = managed(connection, root);
        picture_in_picture(raw(pip)).unwrap();
        let [first, last] = [managed(connection, root), managed(connection, root)];
        assert_ne!(first, last);
        activated(connection, root, first);
        let frame = top_of(connection, pip);
        let at = connection.get_geometry(frame).unwrap().reply().unwrap();
        let want = [
            area[0] + (area[2] - u32::from(at.width)) / 2,
            area[1] + (area[3] - u32::from(at.height)) / 2,
        ];
        let here = [i32::from(at.x), i32::from(at.y)].map(|point| u32::try_from(point).unwrap());
        assert_eq!(here, want, "centred in {area:?}");
    }

    fn a_pip_window_is_moved_from_where_the_pointer_is_only_while_the_button_is_down(
        connection: &RustConnection,
        root: u32,
        pip: u32,
    ) {
        let asked = atom(connection, MOVE_RESIZE).unwrap();
        pointer_at(connection, root, (300, 90));
        move_with_pointer(pip).unwrap();
        pointer_at(connection, root, (210, 70));
        button_is(connection, root, BUTTON_PRESS_EVENT);
        move_with_pointer(pip).unwrap();
        button_is(connection, root, BUTTON_RELEASE_EVENT);
        let heard = next_move_request(connection, asked);
        assert_eq!(heard.window, pip, "the pip window");
        assert_eq!(
            heard.data.as_data32(),
            [210, 70, MOVE, LEFT_BUTTON, FROM_APPLICATION],
            "the first request is the one made with the button down, at the pointer"
        );
    }

    #[test]
    #[ignore = "needs display"]
    fn a_pip_window_is_kept_above_by_the_window_manager_under_its_floats() {
        let (connection, screen) = RustConnection::connect(None).unwrap();
        let root = connection.setup().roots[screen].root;
        let manager = held(&connection, (root, "_NET_SUPPORTING_WM_CHECK"));
        assert!(
            !manager.is_empty(),
            "these cases need a running window manager"
        );
        let watch = ChangeWindowAttributesAux::new()
            .event_mask(EventMask::PROPERTY_CHANGE | EventMask::SUBSTRUCTURE_NOTIFY);
        connection.change_window_attributes(root, &watch).unwrap();
        let pip = the_manager_keeps_a_pip_window_above_on_every_desktop(&connection, root);
        a_float_stays_above_its_pip_owner_when_the_owner_is_raised(&connection, root, pip);
        a_pip_window_is_moved_from_where_the_pointer_is_only_while_the_button_is_down(
            &connection,
            root,
            pip,
        );
        a_pip_window_opens_in_the_middle_of_the_work_area_the_panels_leave_free(&connection, root);
    }

    fn panel_taking_the_top(
        connection: &RustConnection,
        root: u32,
    ) {
        let panel = window_in(connection, root, &CreateWindowAux::new());
        let kind = atom(connection, "_NET_WM_WINDOW_TYPE").unwrap();
        let dock = atom(connection, "_NET_WM_WINDOW_TYPE_DOCK").unwrap();
        connection
            .change_property32(PropMode::REPLACE, panel, kind, AtomEnum::ATOM, &[dock])
            .unwrap();
        let strut = atom(connection, "_NET_WM_STRUT_PARTIAL").unwrap();
        let top = [0, 0, PANEL, 0, 0, 0, 0, 0, 0, 0, 0, 0];
        connection
            .change_property32(PropMode::REPLACE, panel, strut, AtomEnum::CARDINAL, &top)
            .unwrap();
        connection.flush().unwrap();
    }

    fn area_below_the_panel(
        connection: &RustConnection,
        root: u32,
    ) -> Option<[u32; 4]> {
        let areas = held(connection, (root, "_NET_WORKAREA"));
        let area = [areas[0], areas[1], areas[2], areas[3]];
        (area[1] == PANEL).then_some(area)
    }

    fn work_area_below_the_panel(
        connection: &RustConnection,
        root: u32,
    ) -> [u32; 4] {
        let mut area = area_below_the_panel(connection, root);
        while area.is_none() {
            connection.wait_for_event().unwrap();
            area = area_below_the_panel(connection, root);
        }
        area.unwrap()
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
