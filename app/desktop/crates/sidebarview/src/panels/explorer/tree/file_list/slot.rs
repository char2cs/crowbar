use sidebar::FileRow;

pub(crate) enum Slot<'a> {
    File(&'a FileRow),
    Draft { dir: &'a str, depth: u8 },
}
