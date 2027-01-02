#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum Standing<'a> {
    Owned(&'a str),
    PlainThread,
    Unowned,
}
