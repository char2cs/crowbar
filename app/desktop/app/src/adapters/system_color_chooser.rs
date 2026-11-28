use gradient::Rgb;

use crate::shell::ports::color_chooser::ColorChooser;

#[cfg(target_os = "macos")]
const CHANNELS: usize = 3;

#[derive(Debug, Default)]
pub(crate) struct SystemColorChooser {
    #[cfg(target_os = "macos")]
    panel: std::cell::RefCell<Option<platform::ColorPanel>>,
}

#[cfg(target_os = "macos")]
fn report(
    picked: &async_channel::Sender<Rgb>,
    channels: [u8; CHANNELS],
) {
    if picked.try_send(Rgb::from(channels)).is_err() {
        tracing::debug!("the theme editor closed before the colour was chosen");
    }
}

#[cfg(target_os = "macos")]
impl ColorChooser for SystemColorChooser {
    fn choose(
        &self,
        initial: Rgb,
        picked: async_channel::Sender<Rgb>,
    ) {
        // PLATFORM: macos has one colour panel; the old holder must let go before it opens again.
        self.dismiss();
        let chosen = Box::new(move |channels| report(&picked, channels));
        let opened = platform::ColorPanel::open(initial.channels(), chosen);
        *self.panel.borrow_mut() = opened;
    }

    fn dismiss(&self) {
        drop(self.panel.take());
    }
}

// PLATFORM: linux editors take a hex value and never ask for a chooser.
#[cfg(not(target_os = "macos"))]
impl ColorChooser for SystemColorChooser {
    fn choose(
        &self,
        _: Rgb,
        _: async_channel::Sender<Rgb>,
    ) {
    }

    fn dismiss(&self) {}
}

#[cfg(test)]
mod tests {
    use super::*;

    #[cfg(target_os = "macos")]
    #[test]
    fn a_choice_made_after_the_editor_closed_is_dropped() {
        let (picked, chosen) = async_channel::unbounded();
        report(&picked, [1, 2, 3]);
        assert_eq!(chosen.try_recv(), Ok(Rgb::from([1, 2, 3])), "reported");
        drop(chosen);
        report(&picked, [4, 5, 6]);
        assert!(picked.is_closed(), "nobody listens");
    }

    #[test]
    fn off_the_main_thread_no_panel_opens_and_nothing_is_reported() {
        let chooser = SystemColorChooser::default();
        let (picked, chosen) = async_channel::unbounded();
        chooser.choose(Rgb::from([0, 0, 0]), picked);
        chooser.dismiss();
        assert!(chosen.try_recv().is_err(), "nothing chosen");
    }
}
