use std::sync::mpsc;

use webview::{Bounds, Handle, Host, ParentWindow, Visibility};
use x11rb::connection::Connection as _;
use x11rb::protocol::Event;
use x11rb::protocol::shape::{ConnectionExt as _, SK};
use x11rb::protocol::xproto::{
    AtomEnum, ChangeWindowAttributesAux, ClientMessageEvent, ConnectionExt as _, EventMask,
    Rectangle, Screen,
};
use x11rb::rust_connection::RustConnection;
use x11rb::{CURRENT_TIME, NONE};

use super::{
    INSIDE, KEY_WAIT, KEYCODE_A, PAGE_URL, PAGE_WAIT, TestResult, mapped_parent, page_in,
    park_pointer_outside, press, type_key, wait_for,
};

const HOLE: Bounds = Bounds {
    x: 100.0,
    y: 100.0,
    width: 60.0,
    height: 40.0,
};
const WORDS: u8 = 32;
const FILE_INPUT: &str = "document.body.innerHTML = '<input type=file style=\"position:fixed;left:0;top:0;width:300px;height:300px\">'; window.ipc.postMessage('input shown')";

fn heard_until(
    messages: &mpsc::Receiver<String>,
    wanted: &str,
) -> TestResult<Vec<String>> {
    let mut heard = Vec::new();
    let arrived = std::iter::repeat_with(|| messages.recv_timeout(PAGE_WAIT))
        .map(|message| message.map(|text| (text == wanted).then_some(()).ok_or(text)))
        .find_map(|message| match message {
            Ok(Err(other)) => {
                heard.push(other);
                None
            },
            done => Some(done.map(drop)),
        });
    arrived.ok_or("the page fell silent")??;
    Ok(heard)
}

fn takes(
    rows: &[Rectangle],
    (x, y): (i16, i16),
) -> bool {
    rows.iter().any(|row| {
        let (right, bottom) = (
            i32::from(row.x) + i32::from(row.width),
            i32::from(row.y) + i32::from(row.height),
        );
        x >= row.x && y >= row.y && i32::from(x) < right && i32::from(y) < bottom
    })
}

fn the_cutout_is_cut_from_the_window_it_moved_into(
    connection: &RustConnection,
    host: &Host,
    view: &Handle,
    parent: u32,
) -> TestResult {
    view.set_cutout(Some(HOLE))?;
    host.settle()?;
    let held = connection.query_tree(parent)?.reply()?.children;
    let [container] = held.as_slice() else {
        return Err(format!("the new window holds {held:?}").into());
    };
    let rows = connection
        .shape_get_rectangles(*container, SK::INPUT)?
        .reply()?
        .rectangles;
    let found = (takes(&rows, (130, 120)), takes(&rows, (20, 250)));
    assert_eq!(
        found,
        (false, true),
        "(hole, page) take the pointer: {rows:?}"
    );
    view.set_cutout(None)?;
    Ok(())
}

fn atom(
    connection: &RustConnection,
    name: &str,
) -> TestResult<u32> {
    Ok(connection
        .intern_atom(false, name.as_bytes())?
        .reply()?
        .atom)
}

fn transient_for(
    connection: &RustConnection,
    window: u32,
) -> TestResult<Option<u32>> {
    let held = connection
        .get_property(
            false,
            window,
            AtomEnum::WM_TRANSIENT_FOR,
            AtomEnum::WINDOW,
            0,
            1,
        )?
        .reply()?;
    Ok(held.value32().and_then(|mut values| values.next()))
}

fn framed_over(
    connection: &RustConnection,
    event: &Event,
) -> TestResult<Option<(u32, u32)>> {
    let Event::ReparentNotify(framed) = event else {
        return Ok(None);
    };
    let over = transient_for(connection, framed.window)?;
    Ok(over.map(|over| (framed.window, over)))
}

fn managed_dialog(connection: &RustConnection) -> TestResult<(u32, u32)> {
    std::iter::repeat_with(|| -> TestResult<Option<(u32, u32)>> {
        framed_over(connection, &connection.wait_for_event()?)
    })
    .find_map(Result::transpose)
    .ok_or("the event stream ended")?
}

fn close(
    connection: &RustConnection,
    dialog: u32,
) -> TestResult {
    let protocols = atom(connection, "WM_PROTOCOLS")?;
    let delete = atom(connection, "WM_DELETE_WINDOW")?;
    let asked = ClientMessageEvent::new(WORDS, dialog, protocols, [delete, CURRENT_TIME, 0, 0, 0]);
    connection
        .send_event(false, dialog, EventMask::NO_EVENT, asked)?
        .check()?;
    Ok(())
}

fn the_file_chooser_opens_over_the_window_it_moved_into(
    (connection, screen): (&RustConnection, &Screen),
    page: &(Handle, mpsc::Receiver<String>),
    parent: u32,
) -> TestResult {
    page.0.eval(FILE_INPUT)?;
    wait_for(&page.1, "input shown", PAGE_WAIT)?;
    let watch = |mask| ChangeWindowAttributesAux::new().event_mask(mask);
    connection.change_window_attributes(screen.root, &watch(EventMask::SUBSTRUCTURE_NOTIFY))?;
    connection.warp_pointer(NONE, parent, 0, 0, 0, 0, INSIDE, INSIDE)?;
    press(connection, screen)?;
    let (dialog, over) = managed_dialog(connection)?;
    connection.change_window_attributes(screen.root, &watch(EventMask::NO_EVENT))?;
    close(connection, dialog)?;
    assert_eq!(
        over, parent,
        "the chooser is kept over the window the page left"
    );
    Ok(())
}

pub(super) fn a_page_moved_to_another_window_lives_on_there(
    connection: &RustConnection,
    screen: &Screen,
    host: &Host,
) -> TestResult {
    let old = mapped_parent(connection, screen)?;
    let new = mapped_parent(connection, screen)?;
    let page = page_in(host, old, Visibility::Shown)?;
    let (view, messages) = (&page.0, &page.1);
    wait_for(messages, &format!("Loaded({PAGE_URL:?})"), PAGE_WAIT)?;
    view.eval("window.kept = 41")?;
    view.move_to(ParentWindow::X11(new))?;
    connection.destroy_window(old)?.check()?;
    view.eval("window.ipc.postMessage('kept ' + (window.kept + 1))")?;
    let heard = heard_until(messages, "kept 42")?;
    let loaded = |message: &String| message == "ready" || message.starts_with("Loaded");
    assert!(
        !heard.iter().any(loaded),
        "the move loaded the page again: {heard:?}"
    );
    park_pointer_outside(connection, screen)?;
    view.focus()?;
    view.eval("window.ipc.postMessage('focused')")?;
    wait_for(messages, "focused", PAGE_WAIT)?;
    type_key(connection, screen, KEYCODE_A)?;
    assert_eq!(
        wait_for(messages, "key a", KEY_WAIT),
        Ok(()),
        "the page in the new window never saw the key"
    );
    the_cutout_is_cut_from_the_window_it_moved_into(connection, host, view, new)?;
    the_file_chooser_opens_over_the_window_it_moved_into((connection, screen), &page, new)?;
    page.0.destroy()?;
    host.settle()?;
    Ok(())
}
