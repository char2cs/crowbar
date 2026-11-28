use objc2::rc::Retained;
use objc2::runtime::AnyObject;
use objc2::{DefinedClass as _, MainThreadMarker, MainThreadOnly, define_class, msg_send, sel};
use objc2_app_kit::{NSColor, NSColorPanel, NSColorSpace};
use objc2_foundation::NSObject;

const BYTE_SCALE: f64 = 255.0;
const HALF: f64 = 0.5;

pub(crate) const CHANNELS: usize = 3;
pub(crate) type Picked = Box<dyn Fn([u8; CHANNELS])>;

define_class!(
    // PLATFORM: macos reports a chosen colour only by sending an action to a target object.
    #[unsafe(super(NSObject))]
    #[thread_kind = MainThreadOnly]
    #[ivars = Picked]
    pub(crate) struct ColorPick;

    impl ColorPick {
        #[unsafe(method(colorPicked:))]
        fn color_picked(&self, panel: &NSColorPanel) {
            if let Some(channels) = channels_of(&panel.color()) {
                (self.ivars())(channels);
            }
        }
    }
);

impl ColorPick {
    #[expect(unsafe_code, reason = "calls NSObject's designated initializer")]
    pub(crate) fn new(
        picked: Picked,
        main_thread: MainThreadMarker,
    ) -> Retained<Self> {
        let this = Self::alloc(main_thread).set_ivars(picked);
        // SAFETY: `init` is NSObject's designated initializer.
        unsafe { msg_send![super(this), init] }
    }

    #[expect(unsafe_code, reason = "setting the colour panel's target and action")]
    pub(crate) fn aim(
        &self,
        panel: &NSColorPanel,
    ) {
        let target: &AnyObject = self;
        // SAFETY: the panel's owner keeps this target alive until it detaches it.
        unsafe { panel.setTarget(Some(target)) };
        // SAFETY: `colorPicked:` takes the sending panel, which is all this target declares.
        unsafe { panel.setAction(Some(sel!(colorPicked:))) };
    }
}

#[expect(unsafe_code, reason = "clearing the colour panel's target and action")]
pub(crate) fn detach(panel: &NSColorPanel) {
    // SAFETY: no action selector leaves the panel with nothing to send.
    unsafe { panel.setAction(None) };
    // SAFETY: no target is always a valid target.
    unsafe { panel.setTarget(None) };
}

pub(crate) fn color_of(channels: [u8; CHANNELS]) -> Retained<NSColor> {
    let [red, green, blue] = channels.map(|channel| f64::from(channel) / BYTE_SCALE);
    NSColor::colorWithSRGBRed_green_blue_alpha(red, green, blue, 1.0)
}

fn channels_of(color: &NSColor) -> Option<[u8; CHANNELS]> {
    let srgb = color.colorUsingColorSpace(&NSColorSpace::sRGBColorSpace())?;
    let components = [
        srgb.redComponent(),
        srgb.greenComponent(),
        srgb.blueComponent(),
    ];
    Some(components.map(byte))
}

fn byte(component: f64) -> u8 {
    let scaled = component * BYTE_SCALE;
    let nearest = (0..u8::MAX).find(|byte| f64::from(*byte) + HALF > scaled);
    nearest.unwrap_or(u8::MAX)
}

#[cfg(test)]
mod tests {
    use objc2::{ClassType as _, sel};

    use super::*;

    #[test]
    fn the_target_answers_the_action_the_panel_sends() {
        assert!(
            ColorPick::class()
                .instance_method(sel!(colorPicked:))
                .is_some()
        );
    }

    #[test]
    fn a_component_rounds_to_the_nearest_byte() {
        let cases = [(-0.1, 0), (0.0, 0), (0.5, 128), (0.999, 255), (1.2, 255)];
        for (component, want) in cases {
            assert_eq!(byte(component), want, "{component}");
        }
    }

    #[test]
    fn a_colour_reads_back_as_the_bytes_it_was_made_from() {
        for channels in [[0, 0, 0], [255, 128, 1], [18, 52, 86]] {
            let read = channels_of(&color_of(channels));
            assert_eq!(read, Some(channels), "{channels:?}");
        }
    }
}
