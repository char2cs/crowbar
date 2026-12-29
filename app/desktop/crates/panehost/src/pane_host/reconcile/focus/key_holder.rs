use webview::ParentWindow;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum KeyHolder {
    Page(webview::Id),
    Window(ParentWindow),
}
