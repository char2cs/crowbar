use objc2::MainThreadMarker;
use objc2_app_kit::{NSWindow, NSWindowButton, NSWindowCollectionBehavior, NSWindowStyleMask};
use raw_window_handle::RawWindowHandle;

use crate::error::Error;
use crate::macos::window::appkit_parent::AppkitParent;

const HIDDEN_BUTTONS: [NSWindowButton; 2] = [
    NSWindowButton::MiniaturizeButton,
    NSWindowButton::ZoomButton,
];

pub fn picture_in_picture(
    window: RawWindowHandle,
    _: (i32, i32),
) -> Result<(), Error> {
    let RawWindowHandle::AppKit(handle) = window else {
        return Err(Error::ForeignWindow);
    };
    let main_thread = MainThreadMarker::new().ok_or(Error::FloatPanel)?;
    let window = AppkitParent::find(handle.ns_view.as_ptr().addr(), main_thread)
        .and_then(|view| view.window())
        .ok_or(Error::ForeignWindow)?;
    window.setCollectionBehavior(on_every_space(window.collectionBehavior()));
    window.setStyleMask(without_activating(window.styleMask()));
    window.setHidesOnDeactivate(false);
    hide_buttons(&window);
    Ok(())
}

fn on_every_space(behavior: NSWindowCollectionBehavior) -> NSWindowCollectionBehavior {
    let moving = NSWindowCollectionBehavior::MoveToActiveSpace;
    (behavior - moving)
        | NSWindowCollectionBehavior::CanJoinAllSpaces
        | NSWindowCollectionBehavior::FullScreenAuxiliary
}

fn without_activating(mask: NSWindowStyleMask) -> NSWindowStyleMask {
    mask | NSWindowStyleMask::NonactivatingPanel
}

fn hide_buttons(window: &NSWindow) {
    HIDDEN_BUTTONS
        .into_iter()
        .filter_map(|button| window.standardWindowButton(button))
        .for_each(|button| button.setHidden(true));
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_pip_window_joins_every_space_and_full_screen_apps_instead_of_following_the_active_space() {
        let pip = NSWindowCollectionBehavior::CanJoinAllSpaces
            | NSWindowCollectionBehavior::FullScreenAuxiliary;
        let cases = [
            ("a plain window", NSWindowCollectionBehavior::Default, pip),
            (
                "a window that followed the active space",
                NSWindowCollectionBehavior::MoveToActiveSpace,
                pip,
            ),
            (
                "a window kept out of cycling",
                NSWindowCollectionBehavior::IgnoresCycle,
                pip | NSWindowCollectionBehavior::IgnoresCycle,
            ),
        ];
        for (what, before, want) in cases {
            assert_eq!(on_every_space(before), want, "{what}");
        }
    }

    #[test]
    fn a_pip_window_does_not_activate_the_app_and_keeps_the_rest_of_its_style() {
        let nonactivating = NSWindowStyleMask::NonactivatingPanel;
        let titled = NSWindowStyleMask::Titled
            | NSWindowStyleMask::Closable
            | NSWindowStyleMask::Resizable
            | NSWindowStyleMask::FullSizeContentView;
        let cases = [
            ("a borderless window", NSWindowStyleMask::Borderless),
            ("a titled window", titled),
            ("a window that already did not", titled | nonactivating),
        ];
        for (what, before) in cases {
            assert_eq!(without_activating(before), before | nonactivating, "{what}");
        }
    }

    #[test]
    fn a_handle_that_is_not_an_appkit_view_is_refused() {
        let web = RawWindowHandle::Web(raw_window_handle::WebWindowHandle::new(1));
        assert!(matches!(
            picture_in_picture(web, (0, 0)),
            Err(Error::ForeignWindow)
        ));
    }
}
