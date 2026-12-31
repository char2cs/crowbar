use objc2::MainThreadMarker;
use objc2_ui_kit::UIDevice;
use rustix::system::uname;

const UNNAMED: &str = "iPhone";

#[must_use]
pub fn device_name() -> String {
    let main_thread = MainThreadMarker::new();
    main_thread.map_or_else(
        || UNNAMED.to_owned(),
        |main_thread| UIDevice::currentDevice(main_thread).name().to_string(),
    )
}

#[must_use]
pub fn device_machine() -> String {
    uname().machine().to_string_lossy().into_owned()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_phone_has_a_name() {
        assert_ne!(device_name(), "", "a name");
        assert_ne!(device_machine(), "", "a machine");
    }
}
