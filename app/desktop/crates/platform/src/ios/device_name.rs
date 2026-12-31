use objc2::MainThreadMarker;
use objc2_ui_kit::UIDevice;

const UNNAMED: &str = "iPhone";

#[must_use]
pub fn device_name() -> String {
    let main_thread = MainThreadMarker::new();
    main_thread.map_or_else(
        || UNNAMED.to_owned(),
        |main_thread| UIDevice::currentDevice(main_thread).name().to_string(),
    )
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_phone_has_a_name() {
        assert_ne!(device_name(), "");
    }
}
