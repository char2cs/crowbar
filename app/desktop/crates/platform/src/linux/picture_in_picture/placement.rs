use x11rb::errors::ReplyError;
use x11rb::protocol::xproto::{ClientMessageEvent, ConnectionExt as _};
use x11rb::rust_connection::RustConnection;

use super::{FROM_APPLICATION, WORDS, atom, to_the_manager, values};

const WORK_AREA: &str = "_NET_WORKAREA";
const CURRENT_DESKTOP: &str = "_NET_CURRENT_DESKTOP";
const FRAME_EXTENTS: &str = "_NET_FRAME_EXTENTS";
const MOVE_RESIZE_WINDOW: &str = "_NET_MOVERESIZE_WINDOW";
const NORTH_WEST: u32 = 1;
const X_AND_Y: u32 = 0b11 << 8;
const SOURCE_AT: u32 = 12;
const RECT: usize = 4;
type Rect = [u32; RECT];

pub(super) fn moved_into_work_area(
    connection: &RustConnection,
    (root, window): (u32, u32),
    to: [i32; 2],
) -> Result<(), ReplyError> {
    let desktop = values(connection, (root, CURRENT_DESKTOP))?
        .first()
        .copied()
        .unwrap_or_default();
    let areas = values(connection, (root, WORK_AREA))?;
    let from = usize::try_from(desktop).unwrap_or_default() * RECT;
    let area = areas.get(from..from + RECT).map(Rect::try_from);
    let Some(Ok([left, top, room_wide, room_high])) = area else {
        return moved_to(connection, (root, window), to.map(on_screen));
    };
    let [x, y] = to;
    let extents = values(connection, (window, FRAME_EXTENTS))?;
    let [near, far, above, below] = Rect::try_from(extents).unwrap_or_default();
    let size = connection.get_geometry(window)?.reply()?;
    let wide = u32::from(size.width) + near + far;
    let high = u32::from(size.height) + above + below;
    let within = |wanted: i32, start: u32, slack: u32| {
        on_screen(wanted).clamp(start, start.saturating_add(slack))
    };
    let at = [
        within(x, left, room_wide.saturating_sub(wide)),
        within(y, top, room_high.saturating_sub(high)),
    ];
    moved_to(connection, (root, window), at)
}

fn on_screen(coordinate: i32) -> u32 {
    u32::try_from(coordinate).unwrap_or_default()
}

fn moved_to(
    connection: &RustConnection,
    (root, window): (u32, u32),
    at: [u32; 2],
) -> Result<(), ReplyError> {
    let move_resize = atom(connection, MOVE_RESIZE_WINDOW)?;
    let flags = NORTH_WEST | X_AND_Y | (FROM_APPLICATION << SOURCE_AT);
    let asked = ClientMessageEvent::new(WORDS, window, move_resize, [flags, at[0], at[1], 0, 0]);
    connection
        .send_event(false, root, to_the_manager(), asked)?
        .check()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_coordinate_off_the_screen_s_start_lands_on_its_edge() {
        assert_eq!([-40, 0, 40].map(on_screen), [0, 0, 40]);
    }
}
