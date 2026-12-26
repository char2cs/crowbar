mod alert;
mod file_chooser;
#[cfg(any(target_os = "linux", target_os = "macos"))]
pub(crate) mod float;
mod menu;

use gpui::App;

pub(crate) fn install(
    host: &panehost::PaneHost,
    cx: &mut App,
) {
    let desktop = host.desktop();
    file_chooser::install(desktop.clone(), cx);
    menu::install(desktop.clone(), cx);
    alert::install(desktop, cx);
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;
    use webview::MockPlatform;

    use super::*;
    use crate::system::test_support::mock_host;

    #[gpui::test]
    fn menus_dialogs_and_choosers_are_the_desktop_s(cx: &mut TestAppContext) {
        let host = mock_host(&Rc::new(MockPlatform::default()));
        let installed = cx.update(|cx| {
            install(&host, cx);
            (
                cx.has_global::<ui::FileChooser>(),
                cx.has_global::<ui::NativeMenu>(),
                cx.has_global::<ui::NativeAlert>(),
            )
        });
        assert_eq!(installed, (true, true, true));
    }
}
