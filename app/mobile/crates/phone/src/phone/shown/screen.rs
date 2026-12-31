use stage::Page;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Screen {
    Arrival(welcome::Step),
    Dialog,
    Page {
        host: Option<String>,
        page: Page,
        level: u16,
        thread: Option<String>,
    },
}
