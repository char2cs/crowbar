use std::sync::mpsc;
use std::time::Instant;

use webview::{Bounds, Placement, Snapshot, Visibility};
use x11rb::rust_connection::RustConnection;

use super::pixels::{Region, shows_before};
use super::{KEY_WAIT, PAGE_WAIT, SIDE, TestResult, page_in, wait_for};

const CORNER: Region = (0, 0, 100, 100);
const TALL: u16 = 200;
const PLACED: Bounds = Bounds {
    x: 0.0,
    y: 0.0,
    width: 300.0,
    height: 200.0,
};

const BYTES_PER_PIXEL: usize = 4;
const RED_CORNER: &str = "document.documentElement.style.background = '#0000ff';
document.body.innerHTML = '<div style=\"position:fixed;left:0;top:0;width:100px;height:100px;background:#ff0000\"></div>';
requestAnimationFrame(() => requestAnimationFrame(() => window.ipc.postMessage('drawn')))";

fn pixel(
    shot: &Snapshot,
    (x, y): (usize, usize),
) -> Option<[u8; BYTES_PER_PIXEL]> {
    let start = (y * usize::try_from(shot.width).ok()? + x) * BYTES_PER_PIXEL;
    shot.bgra
        .get(start..start + BYTES_PER_PIXEL)?
        .try_into()
        .ok()
}

pub(super) fn a_page_is_pictured_whole_and_revealed_again(
    connection: &RustConnection,
    host: &webview::Host,
    parent: u32,
) -> TestResult {
    let (view, messages) = page_in(host, parent, Visibility::Shown)?;
    view.place(Placement::whole(PLACED))?;
    view.eval(RED_CORNER)?;
    wait_for(&messages, "drawn", PAGE_WAIT)?;
    let (sink, shots) = mpsc::channel();
    view.capture(move |shot| sink.send(shot).unwrap_or_default())?;
    let shot = shots
        .recv_timeout(PAGE_WAIT)?
        .ok_or("no picture was drawn")?;
    let size = (shot.width, shot.height);
    assert_eq!(size, (u32::from(SIDE), u32::from(TALL)), "the placed size");
    assert_eq!(pixel(&shot, (10, 10)), Some([0, 0, 255, 255]), "red corner");
    assert_eq!(
        pixel(&shot, (200, 150)),
        Some([255, 0, 0, 255]),
        "blue ground"
    );
    view.set_visibility(Visibility::Covered)?;
    let gone = shows_before(connection, (parent, CORNER), |lit| lit == 0, deadline())?;
    assert!(gone, "covered");
    let (shown, revealed) = mpsc::channel();
    view.reveal(move || shown.send(()).unwrap_or_default())?;
    revealed.recv_timeout(PAGE_WAIT)?;
    let back = shows_before(connection, (parent, CORNER), |lit| lit > 0, deadline())?;
    assert!(back, "revealed");
    view.destroy()?;
    Ok(())
}

fn deadline() -> Instant {
    Instant::now() + KEY_WAIT
}
