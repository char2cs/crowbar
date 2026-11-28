use layout::Command;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum Closing {
    Panes(Vec<Command>),
    Departed(Vec<Command>),
    Rescue(Vec<Command>),
    Window,
}
